package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/vkgodev/iplatform/internal/config"
	"github.com/vkgodev/iplatform/internal/database"
	"github.com/vkgodev/iplatform/internal/httpserver"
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

	// HTTP Server
	router := httpserver.NewRouter()

	handler := httpserver.Chain(
		httpserver.Logging(appLogger),  // самый внешний
		httpserver.Recovery(appLogger), // перехватывает паники ниже
	)(router)

	srv := httpserver.New(cfg.HTTP, handler, appLogger)

	// Запуск в горутине: main должен слушать сигнал.
	errCh := make(chan error, 1)
	go func() {
		appLogger.Info("http server starting", slog.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	// Wait: сигнал/ошибка сервера
	select {
	case <-ctx.Done():
		appLogger.Info("shutdown signal received")
	case err := <-errCh:
		appLogger.Error("http server failed", slog.Any("error", err))
	}

	// Graceful shutdown
	// Новый ctx, а не отменённый ctx
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		appLogger.Error("http server shutdown", slog.Any("error", err))
	}

	appLogger.Info("service stopped")
}
