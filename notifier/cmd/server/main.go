package main

import (
	"os"
	"os/signal"
	"route256/notifier/internal/app"
	"route256/notifier/internal/infra/config"
	"syscall"

	"golang.org/x/net/context"
)

func main() {
	cfgPath := os.Getenv("CONFIG_FILE")
	cfg, err := config.LoadConfig(cfgPath)
	if err != nil {
		panic(err)
	}

	a, err := app.New(cfg)
	if err != nil {
		panic(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := a.Run(ctx); err != nil {
		panic(err)
	}
}
