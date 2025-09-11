package app

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	grpcApp "route256/loms/internal/app/grpc"
	http_middleware "route256/loms/internal/app/http"
	"route256/loms/internal/domain/repository"
	"route256/loms/internal/domain/service"
	"route256/loms/internal/infra/config"
	"route256/loms/pkg/api/loms/v1"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/pkg/errors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

type App struct {
	grpcAddr string
	httpAddr string

	grpcServer *grpc.Server
	httpServer *http.Server
}

func NewApp(configPath string) (*App, error) {
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return nil, errors.Wrap(err, "config.LoadConfig")
	}

	app := &App{
		grpcAddr: net.JoinHostPort(cfg.Service.Host, fmt.Sprint(cfg.Service.GrpcPort)),
		httpAddr: net.JoinHostPort(cfg.Service.Host, fmt.Sprint(cfg.Service.HTTPPort)),
	}

	orderRepository := repository.NewOrderRepository()
	stocksRepository, err := repository.NewStocksRepository()
	if err != nil {
		return nil, errors.Wrap(err, "repository.NewStocksRepository")
	}

	orderService := service.NewOrderService(orderRepository)
	stocksService := service.NewStocksService(stocksRepository)

	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(grpcApp.ValidationInterceptor()))
	reflection.Register(grpcServer)
	lomsHandler := grpcApp.NewServer(orderService, stocksService)
	loms.RegisterLomsServer(grpcServer, lomsHandler)

	conn, err := grpc.NewClient(
		"dns:///"+app.grpcAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}
	mux := runtime.NewServeMux()
	err = loms.RegisterLomsHandler(context.Background(), mux, conn)
	if err != nil {
		return nil, err
	}

	httpServer := &http.Server{
		Addr:              app.httpAddr,
		Handler:           http_middleware.AllowCORS(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	app.grpcServer = grpcServer
	app.httpServer = httpServer

	return app, nil
}

func (a *App) Run(ctx context.Context) error {
	grpcListener, err := net.Listen("tcp", a.grpcAddr)
	if err != nil {
		return errors.Wrap(err, "net.Listen")
	}

	errCh := make(chan error, 2)
	go func() {
		if err := a.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	go func() {
		if err := a.grpcServer.Serve(grpcListener); err != nil && err != grpc.ErrServerStopped {
			errCh <- err
		}
	}()

	go func() {
		<-ctx.Done()
		a.grpcServer.GracefulStop()
		_ = a.httpServer.Shutdown(ctx)
	}()

	log.Printf("starting LOMS: gRPC %s, HTTP %s", a.grpcAddr, a.httpAddr)
	return <-errCh
}
