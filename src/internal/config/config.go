package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Env         string      `yaml:"env"`
	GoogleDrive GoogleDrive `yaml:"google_drive"`
	YandexDisk  YandexDisk  `yaml:"yandex_disk"`
}

type GoogleDrive struct {
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
	TokenPath    string `yaml:"token_path"`
}

type YandexDisk struct {
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
	TokenPath    string `yaml:"token_path"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)

	if err != nil {
		return nil, err
	}

	var cfg Config

	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}
