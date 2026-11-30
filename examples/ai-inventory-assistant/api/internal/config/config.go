package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	DatabaseURL       string
	CORSOrigins       []string
	OpenRouterAPIKey  string
	OpenRouterModel   string
	OpenRouterBaseURL string
	Port              string
}

func Load() (Config, error) {
	cfg := Config{
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		OpenRouterAPIKey:  os.Getenv("OPENROUTER_API_KEY"),
		OpenRouterModel:   envOr("OPENROUTER_MODEL", "openrouter/free"),
		OpenRouterBaseURL: envOr("OPENROUTER_BASE_URL", "https://openrouter.ai/api/v1"),
		Port:              envOr("PORT", "8080"),
	}
	cfg.CORSOrigins = splitOrigins(os.Getenv("CORS_ORIGINS"))
	if cfg.DatabaseURL == "" || cfg.OpenRouterAPIKey == "" || len(cfg.CORSOrigins) == 0 {
		return Config{}, fmt.Errorf("missing DATABASE_URL, CORS_ORIGINS, or OPENROUTER_API_KEY")
	}
	return cfg, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitOrigins(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		origin := strings.TrimSpace(part)
		if origin != "" {
			out = append(out, origin)
		}
	}
	return out
}
