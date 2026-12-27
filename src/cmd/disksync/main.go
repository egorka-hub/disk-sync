package main

import (
	"context"
	"disksync/src/internal/config"
	"disksync/src/internal/gdrive"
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

	ctx := context.Background()

	_, err = gdrive.New(ctx, cfg.GoogleDrive.ClientID, cfg.GoogleDrive.ClientSecret, cfg.GoogleDrive.TokenPath)
	if err != nil {
		log.Error("failed to authenticate with Google Drive", slog.String("error", err.Error()))
		os.Exit(1)
	}

	log.Info("successfully authenticated with Google Drive")
}
