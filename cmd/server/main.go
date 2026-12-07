package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"dragonfieldserver/cmd/config"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(log)

	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	srv, err := New(cfg, log)
	if err != nil {
		log.Error("init server", "err", err)
		os.Exit(1)
	}

	if err := srv.Start(ctx); err != nil {
		log.Error("server failed", "err", err)
		os.Exit(1)
	}
	log.Info("server stopped")
}
