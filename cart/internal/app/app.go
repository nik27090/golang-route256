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
	"route256/cart/internal/infra/http/middlewares"
	"time"
)

type App struct {
	config *config.Config
	server http.Server
}

func NewApp(configPath string) (*App, error) {
	c, err := config.LoadConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("config.LoadConfig: %w", err)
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

	fmt.Printf("cart listening on http://%s\n", address)

	return app.server.Serve(l)
}

func (app *App) bootstrapHandlers() http.Handler {
	ps, err := productService.New(productService.Opts{
		Scheme:  "http",
		Host:    app.config.ProductService.Host,
		Port:    app.config.ProductService.Port,
		Token:   app.config.ProductService.Token,
		Timeout: 5 * time.Second,
	})
	if err != nil {
		panic(err)
	}

	memRepo := repository.NewInMemoryRepository()
	cs := cartService.New(memRepo, ps)
	s := server.New(cs)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /user/{"+server.UserID+"}/cart", s.GetCartHandler)
	mux.HandleFunc("POST /user/{"+server.UserID+"}/cart/{"+server.SkuID+"}", s.AddItemToCartHandler)
	mux.HandleFunc("DELETE /user/{"+server.UserID+"}/cart/{"+server.SkuID+"}", s.DeleteItemHandler)
	mux.HandleFunc("DELETE /user/{"+server.UserID+"}/cart", s.ClearCartHandler)

	return middlewares.Logging(mux)
}
