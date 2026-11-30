package config

import "testing"

func TestLoadRequiresEnv(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("CORS_ORIGINS", "")
	t.Setenv("OPENROUTER_API_KEY", "")

	_, err := Load()
	if err == nil {
		t.Fatal("expected missing env to fail")
	}
}

func TestLoadDefaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "file:data/shop.db")
	t.Setenv("CORS_ORIGINS", "http://localhost:3000, http://127.0.0.1:3000")
	t.Setenv("OPENROUTER_API_KEY", "test-key")
	t.Setenv("OPENROUTER_MODEL", "")
	t.Setenv("OPENROUTER_BASE_URL", "")
	t.Setenv("PORT", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "8080" {
		t.Fatalf("port %q", cfg.Port)
	}
	if cfg.OpenRouterModel != "openrouter/free" {
		t.Fatalf("model %q", cfg.OpenRouterModel)
	}
	if cfg.OpenRouterBaseURL != "https://openrouter.ai/api/v1" {
		t.Fatalf("base url %q", cfg.OpenRouterBaseURL)
	}
	if len(cfg.CORSOrigins) != 2 || cfg.CORSOrigins[0] != "http://localhost:3000" {
		t.Fatalf("origins %#v", cfg.CORSOrigins)
	}
}
