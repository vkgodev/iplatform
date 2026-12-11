package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/vkgodev/iplatform/internal/config"
	"github.com/vkgodev/iplatform/internal/database"
	"github.com/vkgodev/iplatform/pkg/logger"
)

var (
	version = "dev"
)

func main() {
	// Config
	cfg, err := config.New()
	if err != nil {
		log.Fatalf("init config: %v", err)
	}

	// Logger
	appLogger, err := logger.New(cfg.Logger.Level, cfg.Logger.Format)
	if err != nil {
		log.Fatalf("init logger: %v", err)
	}
	slog.SetDefault(appLogger)

	appLogger.Info("service starting",
		slog.String("service", cfg.ServiceName),
		slog.String("env", string(cfg.Environment)),
		slog.String("version", version),
	)

	// Graceful shutdown context
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Postgres
	pool, err := database.New(ctx, cfg.Postgres)
	if err != nil {
		appLogger.Error("init postgres failed", slog.Any("error", err))
		os.Exit(1)
	}
	defer pool.Close()

	appLogger.Info("postgres connected",
		slog.String("host", cfg.Postgres.Host),
		slog.String("db", cfg.Postgres.Database),
	)

	// TODO
	// repo, service, http

	_ = pool

	<-ctx.Done()
	appLogger.Info("shutdown signal received, exiting")

}
