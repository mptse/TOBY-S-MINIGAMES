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
	return &Config{
		Port:                 port,
		Environment:          getEnv("ENVIRONMENT", "development"),
		DatabaseURL:          getEnv("DATABASE_URL", ""),
		JWTSecret:            getEnv("JWT_SECRET", ""),
		JWTExpirationHours:   expHours,
		StorageDriver:        getEnv("STORAGE_DRIVER", "local"),
		StorageLocalDir:      getEnv("STORAGE_LOCAL_DIR", "uploads"),
		StoragePublicURL:     getEnv("STORAGE_PUBLIC_URL", "http://localhost:"+port+"/uploads"),
		StorageSigningSecret: getEnv("STORAGE_SIGNING_SECRET", ""),
		UpstashBlobToken:     getEnv("UPSTASH_BLOB_TOKEN", ""),
		CORSAllowedOrigins:   parseCSV(getEnv("CORS_ALLOWED_ORIGINS", "")),
		RequireMatchToken:    parseBool(getEnv("REQUIRE_MATCH_TOKEN", "false")),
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
