package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port          string
	NewAPIBaseURL string
	NewAPIKey     string
}

func FromEnv() (Config, error) {
	cfg := Config{
		Port:          getOrDefault("PORT", "8080"),
		NewAPIBaseURL: os.Getenv("NEWAPI_BASE_URL"),
		NewAPIKey:     os.Getenv("NEWAPI_API_KEY"),
	}

	if cfg.NewAPIBaseURL == "" {
		return Config{}, fmt.Errorf("NEWAPI_BASE_URL is required")
	}
	if cfg.NewAPIKey == "" {
		return Config{}, fmt.Errorf("NEWAPI_API_KEY is required")
	}

	return cfg, nil
}

func getOrDefault(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}
