package main

import (
	"log"
	"os"

	"github.com/vkgodev/iplatform/internal/config"
	"github.com/vkgodev/iplatform/pkg/logger"
)

func main() {
	// Config.
	cfg, err := config.New()
	if err != nil {
		log.Print(err)
		os.Exit(1)
	}

	// Logger.
	appLogger, err := logger.New(cfg.Logger.Level, cfg.Logger.Format)
	if err != nil {
		log.Print(err)
		os.Exit(1)
	}
	appLogger.Info("")
}
