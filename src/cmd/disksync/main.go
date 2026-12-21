package main

import (
	"disksync/src/internal/config"
	"disksync/src/internal/lib/logger"
	"log/slog"
	"os"
)

const configPath = "config.yaml"

func main() {
	cfg, err := config.Load(configPath)
	if err != nil {
		logger.New("local").Error("failed to load configuration", slog.String("error", err.Error()))
		os.Exit(1)
	}

	log := logger.New(cfg.Env)

	log.Info("configuration loaded successfully", slog.String("path", configPath))
}
