package app

import (
	_ "embed"
	"fmt"
	"net"
	"net/http"
	"os"
	grpcApp "route256/loms/internal/app/grpc"
	order_repository "route256/loms/internal/domain/repository/order"
	stock_repository "route256/loms/internal/domain/repository/stock"
	loms_service "route256/loms/internal/domain/service/loms"
	order_event_service "route256/loms/internal/domain/service/order_event"
	"route256/loms/internal/infra/config"
	postgres "route256/loms/internal/infra/db"
	"route256/loms/internal/infra/interceptors"
	"route256/loms/internal/infra/kafka"
	"route256/loms/internal/infra/logger"
	"route256/loms/internal/infra/middlewares"
	"route256/loms/internal/infra/tracing"
	"route256/loms/pkg/api/loms/v1"
	"strings"
	"time"

	"google.golang.org/grpc/metadata"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/prometheus/client_golang/prometheus/promhttp"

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
	appName         = "loms"
)

func NewApp(configPath string) (*App, error) {
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return nil, errors.Wrap(err, "config.LoadConfig")
	}

	app := &App{
		grpcAddr: net.JoinHostPort(cfg.Service.Host, fmt.Sprint(cfg.Service.GrpcPort)),
		httpAddr: net.JoinHostPort(cfg.Service.Host, fmt.Sprint(cfg.Service.HTTPPort)),
	}

	logLevel := cfg.Service.LogLevel
	syncLogger, err := logger.Init(appName, logLevel)
	if err != nil {
		panic("logger.Init")
	}

	app.closeFuncs = append(app.closeFuncs, func() {
		_ = syncLogger()
	})

	tm, _, err := tracing.Init(context.Background(), appName, cfg.Jaeger.Host, cfg.Jaeger.Port)
	if err != nil {
		logger.Fatalw("tracing.Init", "err", err)
	}

	storage := strings.ToLower(os.Getenv("LOMS_STORAGE"))
	if storage == "" {
		storage = postgresStorage
	}
	logger.Infow("init storage", "storage", storage)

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

		masterPool, er := postgres.NewPool(context.Background(), masterDSN)
		if er != nil {
			return nil, errors.Wrap(er, "pg master pool")
		}
		app.closeFuncs = append(app.closeFuncs, masterPool.Close)

		replicaPool := masterPool
		if cfg.DBReplica.Host != "" {
			replicaDSN := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
				cfg.DBReplica.User, cfg.DBReplica.Password, cfg.DBReplica.Host, cfg.DBReplica.Port, cfg.DBReplica.DBName,
			)
			if rp, e := postgres.NewPool(context.Background(), replicaDSN); e == nil {
				replicaPool = rp
				app.closeFuncs = append(app.closeFuncs, rp.Close)
			} else {
				logger.Warnw("fallback to master for reads, cannot open replica", "err", err)
			}
		}

		orderRepository = order_repository.NewPostgresOrderRepository(masterPool, replicaPool, tm.Tracer)
		stocksRepository = stock_repository.NewPostgresStocksRepository(masterPool, replicaPool, tm.Tracer)

		txManager = postgres.NewTxManager(masterPool)
	default:
		return nil, fmt.Errorf("unknown LOMS_STORAGE=%q (use 'postgres' or 'memory')", storage)
	}

	kProducer, kProducerCloseFunc, err := newKafkaProducer(cfg)
	if err != nil {
		return nil, err
	}
	app.closeFuncs = append(app.closeFuncs, kProducerCloseFunc)

	orderEventService := order_event_service.NewOrderEventService(cfg.Kafka.Topic, kProducer)

	lomsService := loms_service.NewLomsService(orderRepository, stocksRepository, txManager, tm.Tracer, orderEventService)

	grpcServer := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler(
			otelgrpc.WithTracerProvider(tm.Provider),
			otelgrpc.WithPropagators(tm.Propagator),
		)),
		grpc.ChainUnaryInterceptor(
			interceptors.ValidationInterceptor(),
			interceptors.RequestIDUnaryInterceptor(),
			interceptors.LoggingUnaryInterceptor(),
			interceptors.MetricsUnaryInterceptor(),
		))
	reflection.Register(grpcServer)
	lomsHandler := grpcApp.NewServer(lomsService)
	loms.RegisterLomsServer(grpcServer, lomsHandler)

	conn, err := grpc.NewClient(
		"dns:///"+app.grpcAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler(
			otelgrpc.WithTracerProvider(tm.Provider),
			otelgrpc.WithPropagators(tm.Propagator))),
	)
	if err != nil {
		return nil, err
	}

	mux := runtime.NewServeMux(
		runtime.WithIncomingHeaderMatcher(func(key string) (string, bool) {
			if strings.EqualFold(key, logger.RequestIDHeader) {
				return logger.RequestIDHeader, true
			}
			return runtime.DefaultHeaderMatcher(key)
		}),
		runtime.WithMetadata(func(_ context.Context, r *http.Request) metadata.MD {
			if id := r.Header.Get(logger.RequestIDHeader); id != "" {
				return metadata.Pairs(logger.RequestIDHeader, id)
			}
			return nil
		}),
	)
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

	httpMux.Handle("/metrics", promhttp.Handler())

	otelHTTP := otelhttp.NewHandler(httpMux, "http.gateway",
		otelhttp.WithTracerProvider(tm.Provider),
		otelhttp.WithPropagators(tm.Propagator),
		otelhttp.WithFilter(func(r *http.Request) bool {
			return r.URL.Path != "/metrics"
		}),
	)

	wrapped := middlewares.RequestID(middlewares.HTTPLogging(otelHTTP))
	httpServer := &http.Server{
		Addr:              app.httpAddr,
		Handler:           wrapped,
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

	logger.Infow("starting LOMS: gRPC %s, HTTP %s", a.grpcAddr, a.httpAddr)
	return <-errCh
}

func newKafkaProducer(cfg *config.Config) (*kafka.Producer, func(), error) {
	producerConfig := kafka.ProducerConfig{
		Brokers: []string{cfg.Kafka.Brokers},
		Client:  appName,
		Retries: 100,
	}
	kProducer, err := kafka.NewProducer(producerConfig)
	if err != nil {
		return nil, nil, errors.Wrap(err, "kafka.NewProducer")
	}
	return kProducer, func() { _ = kProducer.Close() }, nil
}
