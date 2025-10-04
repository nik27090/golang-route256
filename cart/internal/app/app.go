package app

import (
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"route256/cart/internal/app/server"
	"route256/cart/internal/domain/cart/repository"
	cartService "route256/cart/internal/domain/cart/service"
	productService "route256/cart/internal/domain/product/service"
	"route256/cart/internal/infra/config"
	grpc_clients "route256/cart/internal/infra/grps/clients"
	"route256/cart/internal/infra/http/middlewares"
	"route256/cart/internal/infra/metrics"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/pkg/errors"
)

type App struct {
	config *config.Config
	server http.Server
}

const maxRequestBodyBytes int64 = 1 << 20

func NewApp(configPath string) (*App, error) {
	c, err := config.LoadConfig(configPath)
	if err != nil {
		return nil, errors.Wrap(err, "config.LoadConfig")
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	app := &App{config: c}
	app.server.Handler = app.bootstrapHandlers()

	return app, nil
}

func (app *App) ListenAndServe() error {
	address := net.JoinHostPort(app.config.Service.Host, fmt.Sprint(app.config.Service.Port))

	l, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}

	slog.Info("cart listening", "addr", address)

	return app.server.Serve(l)
}

func (app *App) bootstrapHandlers() http.Handler {
	ps, err := productService.New(productService.Opts{
		Scheme:  "http",
		Host:    app.config.ProductService.Host,
		Port:    app.config.ProductService.Port,
		Token:   app.config.ProductService.Token,
		Limit:   app.config.ProductService.Limit,
		Burst:   app.config.ProductService.Burst,
		Timeout: 60 * time.Second,
	})
	if err != nil {
		panic(err)
	}

	lomsAddress := net.JoinHostPort(app.config.LomsService.Host, fmt.Sprint(app.config.LomsService.Port))
	lomsClient, err := grpc_clients.NewLomsClient(lomsAddress, metrics.NewGRPCMetrics("app_external"))
	if err != nil {
		panic(err)
	}

	memRepo := repository.NewInMemoryRepository()
	cs := cartService.New(memRepo, ps, lomsClient)
	s := server.New(cs)

	mux := http.NewServeMux()

	mux.Handle(server.MetricRoute, middlewares.WithRouteLabel(
		server.MetricRoute,
		promhttp.Handler(),
	))
	mux.Handle(server.GetCartRoute,
		middlewares.WithRouteLabel(
			server.GetCartRoute,
			http.HandlerFunc(s.GetCartHandler),
		))
	mux.Handle(server.AddItemToCardRoute,
		middlewares.WithRouteLabel(
			server.AddItemToCardRoute,
			http.HandlerFunc(s.AddItemToCartHandler),
		))
	mux.Handle(server.DeleteItemRoute,
		middlewares.WithRouteLabel(
			server.DeleteItemRoute,
			http.HandlerFunc(s.DeleteItemHandler),
		))
	mux.Handle(server.ClearCartRoute,
		middlewares.WithRouteLabel(
			server.ClearCartRoute,
			http.HandlerFunc(s.ClearCartHandler),
		))
	mux.Handle(server.CheckoutRoute,
		middlewares.WithRouteLabel(
			server.CheckoutRoute,
			http.HandlerFunc(s.CheckoutHandler),
		))

	limited := middlewares.BodyLimit(maxRequestBodyBytes)(mux)
	logged := middlewares.Logging(limited)

	return middlewares.HTTPMetrics(metrics.NewHTTPMetrics("app"))(logged)
}
