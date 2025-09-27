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
	"route256/cart/internal/infra/clients"
	"route256/cart/internal/infra/config"
	"route256/cart/internal/infra/http/middlewares"
	"time"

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
	lomsClient, err := clients.NewLomsClient(lomsAddress)
	if err != nil {
		panic(err)
	}

	memRepo := repository.NewInMemoryRepository()
	cs := cartService.New(memRepo, ps, lomsClient)
	s := server.New(cs)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /user/{"+server.UserID+"}/cart", s.GetCartHandler)
	mux.HandleFunc("POST /user/{"+server.UserID+"}/cart/{"+server.SkuID+"}", s.AddItemToCartHandler)
	mux.HandleFunc("DELETE /user/{"+server.UserID+"}/cart/{"+server.SkuID+"}", s.DeleteItemHandler)
	mux.HandleFunc("DELETE /user/{"+server.UserID+"}/cart", s.ClearCartHandler)
	mux.HandleFunc("POST  /checkout/{"+server.UserID+"}", s.CheckoutHandler)

	limited := middlewares.BodyLimit(maxRequestBodyBytes)(mux)

	return middlewares.Logging(limited)
}
