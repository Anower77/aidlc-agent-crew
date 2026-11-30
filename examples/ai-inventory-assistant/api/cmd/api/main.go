package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ai-inventory-assistant/api/internal/config"
	"ai-inventory-assistant/api/internal/db"
	"ai-inventory-assistant/api/internal/httpx"
	"ai-inventory-assistant/api/internal/logging"
	"ai-inventory-assistant/api/internal/shop"
)

func main() {
	os.Exit(run())
}

func run() int {
	log := logging.New()
	cfg, err := config.Load()
	if err != nil {
		log.Error("config", "error", err.Error())
		return 1
	}

	sqlDB, err := db.Open(cfg.DatabaseURL)
	if err != nil {
		log.Error("database", "error", err.Error())
		return 1
	}
	defer func() {
		if err := sqlDB.Close(); err != nil {
			log.Error("database close", "error", err.Error())
		}
	}()

	if err := db.Migrate(sqlDB); err != nil {
		log.Error("migrate", "error", err.Error())
		return 1
	}

	seedCtx, seedCancel := context.WithTimeout(context.Background(), 30*time.Second)
	err = shop.Seed(seedCtx, sqlDB)
	seedCancel()
	if err != nil {
		log.Error("seed", "error", err.Error())
		return 1
	}

	e, err := httpx.New(log, cfg.CORSOrigins, httpx.Messages(shop.New(sqlDB, shop.ModelChooser)))
	if err != nil {
		log.Error("server", "error", err.Error())
		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	log.Info("server starting", "port", cfg.Port)
	if err := httpx.Serve(ctx, e, cfg.Port, log); err != nil {
		log.Error("server", "error", err.Error())
		return 1
	}
	return 0
}
