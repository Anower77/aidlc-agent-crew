package main

import (
	"os"

	"ai-inventory-assistant/api/internal/config"
	"ai-inventory-assistant/api/internal/logging"
)

func main() {
	log := logging.New()
	cfg, err := config.Load()
	if err != nil {
		log.Error("config", "error", err.Error())
		os.Exit(1)
	}
	// The foundation task starts the server. This stub only checks config.
	log.Info("config loaded", "port", cfg.Port, "model", cfg.OpenRouterModel)
}
