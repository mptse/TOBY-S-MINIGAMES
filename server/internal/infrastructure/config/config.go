package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config estructura las variables de configuracion de la aplicacion backend.
type Config struct {
	Port                 string
	Environment          string
	DatabaseURL          string
	JWTSecret            string
	JWTExpirationHours   int
	StorageDriver        string
	StorageLocalDir      string
	StoragePublicURL     string
	StorageSigningSecret string
	UpstashBlobToken     string
	CORSAllowedOrigins   []string
	RequireMatchToken    bool
}

// Load lee las variables de entorno desde el sistema o archivo .env si existe.
func Load() *Config {
	_ = godotenv.Load()

	expHours := 24
	if raw := getEnv("JWT_EXPIRATION_HOURS", ""); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			expHours = parsed
		}
	}

	port := getEnv("PORT", "8080")
	environment := getEnv("ENVIRONMENT", "development")

	corsOrigins := parseCSV(getEnv("CORS_ALLOWED_ORIGINS", ""))
	if len(corsOrigins) == 0 && environment == "development" {
		corsOrigins = developmentCORSOrigins()
	}

	return &Config{
		Port:                 port,
		Environment:          environment,
		DatabaseURL:          getEnv("DATABASE_URL", ""),
		JWTSecret:            getEnv("JWT_SECRET", ""),
		JWTExpirationHours:   expHours,
		StorageDriver:        getEnv("STORAGE_DRIVER", "local"),
		StorageLocalDir:      getEnv("STORAGE_LOCAL_DIR", "uploads"),
		StoragePublicURL:     getEnv("STORAGE_PUBLIC_URL", "http://localhost:"+port+"/uploads"),
		StorageSigningSecret: getEnv("STORAGE_SIGNING_SECRET", ""),
		UpstashBlobToken:     getEnv("UPSTASH_BLOB_TOKEN", ""),
		CORSAllowedOrigins:   corsOrigins,
		RequireMatchToken:    parseBool(getEnv("REQUIRE_MATCH_TOKEN", "false")),
	}
}

// developmentCORSOrigins retorna los origenes permitidos por defecto en desarrollo:
// el cliente Vite (5173) y el mock-client servido por nginx/docker-compose (3000).
func developmentCORSOrigins() []string {
	return []string{
		"http://localhost:5173",
		"http://127.0.0.1:5173",
		"http://localhost:3000",
		"http://127.0.0.1:3000",
	}
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}

func parseCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func parseBool(raw string) bool {
	b, err := strconv.ParseBool(strings.TrimSpace(raw))
	return err == nil && b
}
