package app

import (
	"fmt"
	"net"
	"net/http"
	"route256/cart/internal/app/server"
	"route256/cart/internal/domain/cart/repository"
	cartService "route256/cart/internal/domain/cart/service"
	productService "route256/cart/internal/domain/product/service"
	"route256/cart/internal/infra/config"
	grpc_clients "route256/cart/internal/infra/grps/clients"
	"route256/cart/internal/infra/grps/interceptors"
	"route256/cart/internal/infra/http/middlewares"
	"route256/cart/internal/infra/logger"
	"route256/cart/internal/infra/tracing"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"golang.org/x/net/context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/pkg/errors"
)

type App struct {
	config *config.Config
	server http.Server
}

const (
	appName = "cart"
)

func NewApp(configPath string) (*App, error) {
	c, err := config.LoadConfig(configPath)
	if err != nil {
		return nil, errors.Wrap(err, "config.LoadConfig")
	}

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

	logger.Infow("cart listening", "addr", address)

	return app.server.Serve(l)
}

func (app *App) bootstrapHandlers() http.Handler {
	logLevel := app.config.Service.LogLevel
	syncLogger, err := logger.Init(appName, logLevel)
	if err != nil {
		panic("logger.Init")
	}

	tm, shutdown, err := tracing.Init(context.Background(), appName, app.config.Jaeger.Host, app.config.Jaeger.Port)
	if err != nil {
		logger.Fatalw("tracing init failed", "err", err)
	}
	app.server.RegisterOnShutdown(func() {
		_ = syncLogger()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if er := shutdown(ctx); er != nil {
			logger.Errorw("tracer shutdown failed", "err", er)
		}
	})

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
		logger.Fatalw("product service init failed", "err", err)
	}

	lomsAddress := net.JoinHostPort(app.config.LomsService.Host, fmt.Sprint(app.config.LomsService.Port))
	lomsOpts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(
			otelgrpc.NewClientHandler(
				otelgrpc.WithTracerProvider(tm.Provider),
				otelgrpc.WithPropagators(tm.Propagator),
			)),
		grpc.WithChainUnaryInterceptor(
			interceptors.RequestIDUnaryClientInterceptor(),
			interceptors.MetricsUnaryInterceptor(),
		),
	}
	lomsClient, err := grpc_clients.NewLomsClient(lomsAddress, lomsOpts)
	if err != nil {
		logger.Fatalw("loms client init failed", "err", err)
	}

	memRepo := repository.NewInMemoryRepository()
	cs := cartService.New(memRepo, ps, lomsClient, tm.Tracer)
	s := server.New(cs, tm.Tracer)

	mux := http.NewServeMux()

	mux.Handle(server.MetricRoute, promhttp.Handler())
	mux.Handle(server.GetCartRoute,
		middlewares.ApplyMiddlewares(server.GetCartRoute, http.HandlerFunc(s.GetCartHandler), tm.Tracer))
	mux.Handle(server.AddItemToCardRoute,
		middlewares.ApplyMiddlewares(server.AddItemToCardRoute, http.HandlerFunc(s.AddItemToCartHandler), tm.Tracer))
	mux.Handle(server.DeleteItemRoute,
		middlewares.ApplyMiddlewares(server.DeleteItemRoute, http.HandlerFunc(s.DeleteItemHandler), tm.Tracer))
	mux.Handle(server.ClearCartRoute,
		middlewares.ApplyMiddlewares(server.ClearCartRoute, http.HandlerFunc(s.ClearCartHandler), tm.Tracer))
	mux.Handle(server.CheckoutRoute,
		middlewares.ApplyMiddlewares(server.CheckoutRoute, http.HandlerFunc(s.CheckoutHandler), tm.Tracer))

	return mux
}
