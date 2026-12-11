package config

import (
	"errors"
	"fmt"
	"net/url"
	"time"
)

// PostgresConfig — параметры подключения и пула pgxpool.
type PostgresConfig struct {
	Host     string `env:"POSTGRES_HOST"     envDefault:"localhost"`
	Port     string `env:"POSTGRES_PORT"     envDefault:"5432"`
	Username string `env:"POSTGRES_USERNAME,required"`
	Password string `env:"POSTGRES_PASSWORD,required"`
	Database string `env:"POSTGRES_DATABASE,required"`
	SSLMode  string `env:"POSTGRES_SSLMODE"  envDefault:"disable"`

	ApplicationName string `env:"POSTGRES_APPLICATION_NAME"`

	MaxConns int32 `env:"POSTGRES_MAX_CONNS" envDefault:"10"`
	MinConns int32 `env:"POSTGRES_MIN_CONNS" envDefault:"2"`

	MaxConnLifetime       time.Duration `env:"POSTGRES_MAX_CONN_LIFETIME"        envDefault:"1h"`
	MaxConnLifetimeJitter time.Duration `env:"POSTGRES_MAX_CONN_LIFETIME_JITTER" envDefault:"10m"`
	MaxConnIdleTime       time.Duration `env:"POSTGRES_MAX_CONN_IDLE_TIME" envDefault:"30m"`
	HealthCheckPeriod     time.Duration `env:"POSTGRES_HEALTH_CHECK_PERIOD" envDefault:"1m"`
	ConnectTimeout        time.Duration `env:"POSTGRES_CONNECT_TIMEOUT" envDefault:"5s"`
}

// DSN собирает строку подключения в URL-формате
func (c PostgresConfig) DSN() string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.Username, c.Password),
		Host:   fmt.Sprintf("%s:%s", c.Host, c.Port),
		Path:   c.Database,
	}

	q := u.Query()
	q.Set("sslmode", c.SSLMode)
	q.Set("application_name", c.ApplicationName)
	q.Set("connect_timeout", c.ConnectTimeout.String())
	u.RawQuery = q.Encode()

	return u.String()
}

func (c PostgresConfig) Validate() error {
	if c.MaxConns <= 0 {
		return errors.New("max_conns must be > 0")
	}
	if c.MinConns < 0 {
		return errors.New("min_conns must be >= 0")
	}
	if c.MinConns > c.MaxConns {
		return fmt.Errorf("min_conns (%d) > max_conns (%d)", c.MinConns, c.MaxConns)
	}
	if c.MaxConnIdleTime > c.MaxConnLifetime {
		return fmt.Errorf("max_conn_idle_time (%s) > max_conn_lifetime (%s)",
			c.MaxConnIdleTime, c.MaxConnLifetime)
	}
	if c.MaxConnLifetimeJitter > c.MaxConnLifetime {
		return fmt.Errorf("max_conn_lifetime_jitter (%s) > max_conn_lifetime (%s)",
			c.MaxConnLifetimeJitter, c.MaxConnLifetime)
	}
	return nil
}
