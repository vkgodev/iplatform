package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

// Environment — режим работы сервиса.
type Environment string

const (
	EnvDev  Environment = "dev"
	EnvProd Environment = "prod"
)

func (e *Environment) UnmarshalText(text []byte) error {
	switch Environment(text) {
	case EnvDev, EnvProd:
		*e = Environment(text)
		return nil
	default:
		return fmt.Errorf("invalid environment %q: must be one of dev|stage|prod", text)
	}
}

func (e Environment) IsDev() bool  { return e == EnvDev }
func (e Environment) IsProd() bool { return e == EnvProd }

// Config — корневая конфигурация приложения.
type Config struct {
	ServiceName string      `env:"SERVICE_NAME,required"`
	Environment Environment `env:"APP_ENV" envDefault:"dev"`
	HTTPPort    int         `env:"HTTP_PORT" envDefault:"8080"`

	Postgres PostgresConfig
	Logger   Logger
}

// New загружает конфигурацию из переменных окружения.
//
// В dev-режиме сначала подгружается .env (для локальной разработки).
// В stage/prod .env игнорируется — переменные приходят от Docker/Kubernetes.
func New() (*Config, error) {
	appEnv := Environment(os.Getenv("APP_ENV"))
	if appEnv == "" {
		appEnv = EnvDev
	}

	if appEnv.IsDev() {
		if err := loadDotEnv(); err != nil {
			return nil, err
		}
	}

	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	if cfg.Postgres.ApplicationName == "" {
		cfg.Postgres.ApplicationName = cfg.ServiceName
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return &cfg, nil
}

// loadDotEnv подгружает .env из текущей директории
func loadDotEnv() error {
	err := godotenv.Load()
	if err == nil || errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return fmt.Errorf("load .env: %w", err)
}

func (c Config) Validate() error {
	if c.HTTPPort < 1 || c.HTTPPort > 65535 {
		return fmt.Errorf("http_port must be in 1..65535, got %d", c.HTTPPort)
	}
	if err := c.Postgres.Validate(); err != nil {
		return fmt.Errorf("postgres: %w", err)
	}
	return nil
}
