package config

import (
	"errors"
	"fmt"
	"time"
)

// HTTPConfig — настройки http.Server.
type HTTPConfig struct {
	Port              int           `env:"HTTP_PORT" envDefault:"8080"`
	ReadHeaderTimeout time.Duration `env:"HTTP_READ_HEADER_TIMEOUT" envDefault:"5s"`
	ReadTimeout       time.Duration `env:"HTTP_READ_TIMEOUT" envDefault:"10s"`
	WriteTimeout      time.Duration `env:"HTTP_WRITE_TIMEOUT" envDefault:"15s"`
	IdleTimeout       time.Duration `env:"HTTP_IDLE_TIMEOUT" envDefault:"60s"`
	MaxHeaderBytes    int           `env:"HTTP_MAX_HEADER_BYTES" envDefault:"1048576"`
	ShutdownTimeout   time.Duration `env:"HTTP_SHUTDOWN_TIMEOUT" envDefault:"10s"`
}

func (c HTTPConfig) Validate() error {
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("http port must be in 1..65535, got %d", c.Port)
	}

	if c.ReadHeaderTimeout <= 0 {
		return errors.New("http_read_header_timeout must be > 0")
	}
	if c.ReadTimeout <= 0 {
		return errors.New("http_read_timeout must be > 0")
	}
	if c.WriteTimeout <= 0 {
		return errors.New("http_write_timeout must be > 0")
	}
	if c.IdleTimeout < 0 {
		return errors.New("http_idle_timeout must be >= 0")
	}

	if c.ReadHeaderTimeout > c.ReadTimeout {
		return fmt.Errorf("http_read_header_timeout (%s) > http_read_timeout (%s)",
			c.ReadHeaderTimeout, c.ReadTimeout)
	}
	return nil
}
