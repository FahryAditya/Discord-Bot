package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"discord-bot/internal/app"
	"discord-bot/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Config error: %v", err)
	}

	application, err := app.New(cfg)
	if err != nil {
		log.Fatalf("App init error: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := application.Run(ctx); err != nil {
		log.Fatalf("App run error: %v", err)
	}
}
