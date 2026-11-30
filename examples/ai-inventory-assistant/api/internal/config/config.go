package config

import (
	"fmt"
	"os"
)

type Config struct {
	DatabaseURL       string
	CORSOrigins       string
	OpenRouterAPIKey  string
	OpenRouterModel   string
	OpenRouterBaseURL string
	Port              string
}

func Load() (Config, error) {
	cfg := Config{
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		CORSOrigins:       os.Getenv("CORS_ORIGINS"),
		OpenRouterAPIKey:  os.Getenv("OPENROUTER_API_KEY"),
		OpenRouterModel:   envOr("OPENROUTER_MODEL", "openrouter/free"),
		OpenRouterBaseURL: envOr("OPENROUTER_BASE_URL", "https://openrouter.ai/api/v1"),
		Port:              envOr("PORT", "8080"),
	}
	if cfg.DatabaseURL == "" || cfg.CORSOrigins == "" || cfg.OpenRouterAPIKey == "" {
		return Config{}, fmt.Errorf("DATABASE_URL, CORS_ORIGINS, and OPENROUTER_API_KEY are required")
	}
	return cfg, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
