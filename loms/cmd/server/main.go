package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"route256/loms/internal/app"
	"syscall"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	application, err := app.NewApp(os.Getenv("CONFIG_FILE"))
	if err != nil {
		panic(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := application.Run(ctx); err != nil {
		log.Fatalf("loms stopped with error: %v", err)
	}
}
