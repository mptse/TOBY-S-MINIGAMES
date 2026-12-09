package config

import (
	"os"
	"testing"
)

func TestLoad_Defaults(t *testing.T) {
	os.Clearenv()

	cfg := Load()

	if cfg.Port != "8080" {
		t.Errorf("expected Port=8080, got %s", cfg.Port)
	}
	if cfg.Environment != "development" {
		t.Errorf("expected Environment=development, got %s", cfg.Environment)
	}
	if cfg.DatabaseURL != "" {
		t.Errorf("expected empty default DatabaseURL, got %s", cfg.DatabaseURL)
	}
}

func TestLoad_CustomEnv(t *testing.T) {
	os.Setenv("PORT", "9090")
	os.Setenv("ENVIRONMENT", "production")
	os.Setenv("DATABASE_URL", "postgres://test:postgres@localhost:5432/testdb")
	defer os.Clearenv()

	cfg := Load()

	if cfg.Port != "9090" {
		t.Errorf("expected Port=9090, got %s", cfg.Port)
	}
	if cfg.Environment != "production" {
		t.Errorf("expected Environment=production, got %s", cfg.Environment)
	}
	if cfg.DatabaseURL != "postgres://test:postgres@localhost:5432/testdb" {
		t.Errorf("expected custom DatabaseURL, got %s", cfg.DatabaseURL)
	}
}

func TestLoad_DevelopmentCORSDefaults(t *testing.T) {
	os.Clearenv()

	cfg := Load()

	want := map[string]bool{
		"http://localhost:5173": false,
		"http://localhost:3000": false,
	}
	for _, origin := range cfg.CORSAllowedOrigins {
		if _, ok := want[origin]; ok {
			want[origin] = true
		}
	}
	for origin, found := range want {
		if !found {
			t.Errorf("expected development CORS origin %s, got %v", origin, cfg.CORSAllowedOrigins)
		}
	}
}

func TestLoad_CustomCORSOrigins(t *testing.T) {
	os.Clearenv()
	os.Setenv("CORS_ALLOWED_ORIGINS", "https://app.example.com, https://admin.example.com")
	defer os.Clearenv()

	cfg := Load()

	if len(cfg.CORSAllowedOrigins) != 2 {
		t.Fatalf("expected 2 CORS origins, got %v", cfg.CORSAllowedOrigins)
	}
	if cfg.CORSAllowedOrigins[0] != "https://app.example.com" || cfg.CORSAllowedOrigins[1] != "https://admin.example.com" {
		t.Errorf("unexpected CORS origins: %v", cfg.CORSAllowedOrigins)
	}
}
