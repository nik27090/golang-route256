package app

import (
	_ "embed"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	grpcApp "route256/loms/internal/app/grpc"
	order_repository "route256/loms/internal/domain/repository/order"
	stock_repository "route256/loms/internal/domain/repository/stock"
	loms_service "route256/loms/internal/domain/service/loms"
	"route256/loms/internal/infra/config"
	postgres "route256/loms/internal/infra/db"
	"route256/loms/migrations"
	"route256/loms/pkg/api/loms/v1"
	"strings"
	"time"

	"github.com/go-openapi/runtime/middleware"
	"golang.org/x/net/context"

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

	closeFuncs []func()
}

//go:embed http/openapiv2/loms.swagger.json
var swaggerDoc []byte

const (
	postgresStorage = "postgres"
	memoryStorage   = "memory"
)

func NewApp(configPath string) (*App, error) {
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return nil, errors.Wrap(err, "config.LoadConfig")
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	app := &App{
		grpcAddr: net.JoinHostPort(cfg.Service.Host, fmt.Sprint(cfg.Service.GrpcPort)),
		httpAddr: net.JoinHostPort(cfg.Service.Host, fmt.Sprint(cfg.Service.HTTPPort)),
	}

	storage := strings.ToLower(os.Getenv("LOMS_STORAGE"))
	if storage == "" {
		storage = postgresStorage
	}
	slog.Info("initializing repositories", "storage", storage)

	var (
		orderRepository  loms_service.OrderRepository
		stocksRepository loms_service.StocksRepository
		txManager        loms_service.TxManager
	)

	switch storage {
	case memoryStorage:
		orderRepository = order_repository.NewOrderRepository()
		stocksRepository, err = stock_repository.NewStocksRepository()
		if err != nil {
			return nil, errors.Wrap(err, "repository.NewStocksRepository")
		}
		txManager = postgres.NoopTxManager{}
	case postgresStorage:
		masterDSN := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
			cfg.DBMaster.User, cfg.DBMaster.Password, cfg.DBMaster.Host, cfg.DBMaster.Port, cfg.DBMaster.DBName,
		)

		if er := migrations.Up(context.Background(), masterDSN); er != nil {
			return nil, errors.Wrap(er, "apply goose migrations")
		}

		masterPool, er := postgres.NewPool(context.Background(), masterDSN)
		if er != nil {
			return nil, errors.Wrap(er, "pg master pool")
		}
		app.closeFuncs = append(app.closeFuncs, func() { masterPool.Close() })

		replicaPool := masterPool
		if cfg.DBReplica.Host != "" {
			replicaDSN := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
				cfg.DBReplica.User, cfg.DBReplica.Password, cfg.DBReplica.Host, cfg.DBReplica.Port, cfg.DBReplica.DBName,
			)
			if rp, e := postgres.NewPool(context.Background(), replicaDSN); e == nil {
				replicaPool = rp
				app.closeFuncs = append(app.closeFuncs, func() { rp.Close() })
			} else {
				slog.Warn("fallback to master for reads; cannot open replica", "err", err)
				return nil, errors.Wrap(e, "open replica pool")
			}
			app.closeFuncs = append(app.closeFuncs, func() { replicaPool.Close() })
		}

		orderRepository = order_repository.NewPostgresOrderRepository(masterPool, replicaPool)
		stocksRepository = stock_repository.NewPostgresStocksRepository(masterPool, replicaPool)

		txManager = postgres.NewTxManager(masterPool)
	default:
		return nil, fmt.Errorf("unknown LOMS_STORAGE=%q (use 'postgres' or 'memory')", storage)
	}

	lomsService := loms_service.NewLomsService(orderRepository, stocksRepository, txManager)

	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(grpcApp.ValidationInterceptor()))
	reflection.Register(grpcServer)
	lomsHandler := grpcApp.NewServer(lomsService)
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

	swaggerJSON := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(swaggerDoc)
	})
	swaggerUI := middleware.SwaggerUI(middleware.SwaggerUIOpts{
		SpecURL: "/swagger.json",
		Path:    "/swagger",
	}, nil)

	httpMux := http.NewServeMux()
	httpMux.Handle("/swagger.json", swaggerJSON)
	httpMux.Handle("/swagger", swaggerUI)
	httpMux.Handle("/", mux)

	httpServer := &http.Server{
		Addr:              app.httpAddr,
		Handler:           httpMux,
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
		for i := len(a.closeFuncs) - 1; i >= 0; i-- {
			a.closeFuncs[i]()
		}
	}()

	log.Printf("starting LOMS: gRPC %s, HTTP %s", a.grpcAddr, a.httpAddr)
	return <-errCh
}
