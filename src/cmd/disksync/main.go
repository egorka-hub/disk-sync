package main

import (
	"context"
	"disksync/src/internal/config"
	"disksync/src/internal/gdrive"
	"disksync/src/internal/lib/logger"
	"disksync/src/internal/ydisk"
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

	client, err := gdrive.New(ctx, cfg.GoogleDrive.ClientID, cfg.GoogleDrive.ClientSecret, cfg.GoogleDrive.TokenPath)
	if err != nil {
		log.Error("failed to authenticate with Google Drive", slog.String("error", err.Error()))
		os.Exit(1)
	}

	log.Info("successfully authenticated with Google Drive")

	files, err := client.ListFiles(ctx)
	if err != nil {
		log.Error("failed to read Google Drive files", slog.String("error", err.Error()))
		os.Exit(1)
	}

	log.Info("found Google Drive files", slog.Int("count", len(files)))

	for _, f := range files {
		log.Info(" - File", slog.String("name", f.Name))
	}

	_, err = ydisk.New(ctx, cfg.YandexDisk.ClientID, cfg.YandexDisk.ClientSecret, cfg.YandexDisk.TokenPath)
	if err != nil {
		log.Error("failed to authenticate with Yandex Disk", slog.String("error", err.Error()))
		os.Exit(1)
	}

	log.Info("successfully authenticated with Yandex Disk")
}
