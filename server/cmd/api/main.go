package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/toby-minigames/server/internal/infrastructure/config"
	httpserver "github.com/toby-minigames/server/internal/infrastructure/http"
	"github.com/toby-minigames/server/internal/shared/database"
	"github.com/toby-minigames/server/internal/shared/security"
	"github.com/toby-minigames/server/internal/shared/storage"
	localstorage "github.com/toby-minigames/server/internal/shared/storage/local"
)

func main() {
	cfg := config.Load()

	log.Printf("Starting Toby's Minigames Backend in environment: %s (port: %s)", cfg.Environment, cfg.Port)

	if cfg.DatabaseURL == "" {
		log.Fatal("[FATAL] DATABASE_URL must be configured")
	}
	if cfg.JWTSecret == "" {
		log.Fatal("[FATAL] JWT_SECRET must be configured")
	}

	db, err := database.NewConnection(cfg.DatabaseURL, cfg.Environment, database.DefaultPoolConfig())
	if err != nil {
		log.Fatalf("[FATAL] Could not connect to database: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := database.Ping(ctx, db); err != nil {
		log.Fatalf("[FATAL] Database ping failed: %v", err)
	}

	jwtMgr, err := security.NewJWTManager(cfg.JWTSecret, cfg.JWTExpirationHours)
	if err != nil {
		log.Fatalf("[FATAL] Failed to initialize JWT manager: %v", err)
	}

	blobStorage, localUploadDir, err := initStorage(cfg)
	if err != nil {
		log.Fatalf("[FATAL] Failed to initialize storage: %v", err)
	}

	router := httpserver.NewRouterWithStorage(db, jwtMgr, cfg.Environment, blobStorage, localUploadDir)
	log.Printf("[OK] HTTP server listening on :%s", cfg.Port)

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("[FATAL] Server terminated with error: %v", err)
	}
}

func initStorage(cfg *config.Config) (storage.BlobStorage, string, error) {
	switch strings.ToLower(strings.TrimSpace(cfg.StorageDriver)) {
	case "", "local":
		store, err := localstorage.New(cfg.StorageLocalDir, cfg.StoragePublicURL)
		if err != nil {
			return nil, "", err
		}
		dir := cfg.StorageLocalDir
		if strings.TrimSpace(dir) == "" {
			dir = localstorage.DefaultBaseDir
		}
		return store, dir, nil
	case "upstash":
		store, err := storage.NewUpstashStorage(cfg.UpstashBlobToken)
		if err != nil {
			return nil, "", err
		}
		return store, "", nil
	default:
		return nil, "", fmt.Errorf("unsupported STORAGE_DRIVER: %s", cfg.StorageDriver)
	}
}
