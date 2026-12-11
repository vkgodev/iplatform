package httpserver

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/vkgodev/iplatform/internal/config"
)

// Server — обёртка над http.Server с таймаутами из config.HTTPConfig.
type Server struct {
	*http.Server
}

// New создаёт HTTP-сервер, готовый к ListenAndServe.
// Встраивание *http.Server даёт доступ к srv.ListenAndServe() и srv.Shutdown(ctx) напрямую.
func New(cfg config.HTTPConfig, handler http.Handler, logger *slog.Logger) *Server {
	return &Server{
		Server: &http.Server{
			Addr:              fmt.Sprintf(":%d", cfg.Port),
			Handler:           handler,
			ReadHeaderTimeout: cfg.ReadHeaderTimeout,
			ReadTimeout:       cfg.ReadTimeout,
			WriteTimeout:      cfg.WriteTimeout,
			IdleTimeout:       cfg.IdleTimeout,
			MaxHeaderBytes:    cfg.MaxHeaderBytes,
			ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
		},
	}
}
