package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"route256/notifier/internal/infra/config"
	"route256/notifier/internal/infra/kafka"
	"route256/notifier/internal/infra/logger"
	"time"
)

type App struct {
	cfg      *config.Config
	consumer *kafka.Consumer
	httpSrv  *http.Server
}

const appName = "notifier"

func New(cfg *config.Config) (*App, error) {
	syncFn, err := logger.Init(cfg.Service.LogLevel, appName)
	if err != nil {
		return nil, fmt.Errorf("logger.Init: %w", err)
	}

	handle := func(_ context.Context, ev kafka.OrderEvent) error {
		logger.Infow("order event", "order_id", ev.OrderID, "status", ev.Status, "moment", ev.Moment)
		return nil
	}
	cons, err := kafka.NewConsumer(
		[]string{cfg.Kafka.Brokers},
		cfg.Kafka.ConsumerGroupID,
		cfg.Kafka.Topic,
		handle,
	)
	if err != nil {
		_ = syncFn()
		return nil, fmt.Errorf("kafka.NewConsumer: %w", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })

	srv := &http.Server{
		Addr:              fmt.Sprintf("%s:%d", cfg.Service.Host, cfg.Service.Port),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return &App{
		cfg:      cfg,
		consumer: cons,
		httpSrv:  srv,
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 2)
	go func() {
		logger.Infow("http listen", "addr", a.httpSrv.Addr)
		if err := a.httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	go func() {
		logger.Infow("kafka consume start", "brokers", a.cfg.Kafka.Brokers, "group", a.cfg.Kafka.ConsumerGroupID, "topic", a.cfg.Kafka.Topic)
		if err := a.consumer.Run(ctx); err != nil && ctx.Err() == nil {
			errCh <- err
		}
	}()

	go func() {
		<-ctx.Done()
		shCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = a.httpSrv.Shutdown(shCtx)
		_ = a.consumer.Close()
	}()

	select {
	case <-ctx.Done():
		return nil
	case err := <-errCh:
		return err
	}
}
