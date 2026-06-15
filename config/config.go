package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	TronGrid TronGridConfig
	Telegram TelegramConfig
}

type TronGridConfig struct {
	BaseURL string
	APIKey  string
}

type TelegramConfig struct {
	Token  string
	Admins []int64
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		TronGrid: TronGridConfig{
			BaseURL: envOrDefault("TRONGRID_URL", "https://api.trongrid.io"),
			APIKey:  os.Getenv("TRONGRID_API_KEY"),
		},
		Telegram: TelegramConfig{
			Token: os.Getenv("TELEGRAM_BOT_TOKEN"),
		},
	}

	if cfg.Telegram.Token == "" {
		return nil, fmt.Errorf("TELEGRAM_BOT_TOKEN is required")
	}

	admins, err := parseAdmins(os.Getenv("TELEGRAM_ADMINS"))
	if err != nil {
		return nil, fmt.Errorf("parse TELEGRAM_ADMINS: %w", err)
	}
	if len(admins) == 0 {
		return nil, fmt.Errorf("TELEGRAM_ADMINS must contain at least one user ID")
	}
	cfg.Telegram.Admins = admins

	return cfg, nil
}

func parseAdmins(raw string) ([]int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}

	parts := strings.Split(raw, ",")
	admins := make([]int64, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid admin ID %q: %w", part, err)
		}
		admins = append(admins, id)
	}
	return admins, nil
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
