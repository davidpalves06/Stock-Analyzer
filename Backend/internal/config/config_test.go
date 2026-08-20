package config

import (
	"testing"
	"time"
)

func TestLoadUsesEnvironmentAndDefaults(t *testing.T) {
	t.Setenv("ALPHAVANTAGE_HOST", "https://alpha.example")
	t.Setenv("ALPHAVANTAGE_APIKEY", "alpha-key")
	t.Setenv("FMP_HOST", "https://fmp.example")
	t.Setenv("FMP_APIKEY", "fmp-key")
	t.Setenv("POSTGRES_HOST", "db.example")
	t.Setenv("POSTGRES_PORT", "6432")
	t.Setenv("POSTGRES_USER", "db-user")
	t.Setenv("POSTGRES_PASSWORD", "db-password")
	t.Setenv("POSTGRES_DB", "db-name")
	t.Setenv("POSTGRES_SSLMODE", "require")
	t.Setenv("SERVER_ADDRESS", "127.0.0.1:9090")
	t.Setenv("JWT_SECRET", "jwt-secret")
	t.Setenv("JWT_ACCESS_TTL_MINUTES", "30")
	t.Setenv("JWT_REFRESH_TTL_DAYS", "2")

	cfg := Load()
	if cfg.AlphaVantage.Host != "https://alpha.example" || cfg.AlphaVantage.APIKey != "alpha-key" {
		t.Fatalf("unexpected AlphaVantage config: %+v", cfg.AlphaVantage)
	}
	if cfg.FMP.Host != "https://fmp.example" || cfg.FMP.APIKey != "fmp-key" {
		t.Fatalf("unexpected FMP config: %+v", cfg.FMP)
	}
	if cfg.Database.Host != "db.example" || cfg.Database.Port != 6432 || cfg.Database.User != "db-user" || cfg.Database.Password != "db-password" || cfg.Database.Name != "db-name" || cfg.Database.SSLMode != "require" {
		t.Fatalf("unexpected database config: %+v", cfg.Database)
	}
	if cfg.Server.Address != "127.0.0.1:9090" {
		t.Fatalf("Server.Address = %q", cfg.Server.Address)
	}
	if cfg.JWT.Secret != "jwt-secret" || cfg.JWT.AccessTTL != 30*time.Minute || cfg.JWT.RefreshTTL != 2*24*time.Hour {
		t.Fatalf("unexpected JWT config: %+v", cfg.JWT)
	}
}

func TestLoadUsesDatabaseAndServerDefaults(t *testing.T) {
	for _, key := range []string{
		"POSTGRES_HOST", "POSTGRES_PORT", "POSTGRES_USER", "POSTGRES_PASSWORD",
		"POSTGRES_DB", "POSTGRES_SSLMODE", "SERVER_ADDRESS", "JWT_ACCESS_TTL_MINUTES", "JWT_REFRESH_TTL_DAYS",
	} {
		t.Setenv(key, "")
	}
	t.Setenv("ALPHAVANTAGE_HOST", "alpha")
	t.Setenv("ALPHAVANTAGE_APIKEY", "alpha-key")
	t.Setenv("FMP_HOST", "fmp")
	t.Setenv("FMP_APIKEY", "fmp-key")
	t.Setenv("JWT_SECRET", "jwt-secret")

	cfg := Load()
	if cfg.Database != (DatabaseConfig{"localhost", 5432, "stockanalyzer", "stockanalyzer", "stockanalyzer", "disable"}) {
		t.Fatalf("unexpected database defaults: %+v", cfg.Database)
	}
	if cfg.Server.Address != ":8080" {
		t.Fatalf("Server.Address = %q, want :8080", cfg.Server.Address)
	}
	if cfg.JWT.AccessTTL != 15*time.Minute || cfg.JWT.RefreshTTL != 7*24*time.Hour {
		t.Fatalf("JWT TTLs = %v/%v, want 15m/168h", cfg.JWT.AccessTTL, cfg.JWT.RefreshTTL)
	}
}

func TestEnvIntOrDefault(t *testing.T) {
	t.Setenv("TEST_PORT", "1234")
	if got := envIntOrDefault("TEST_PORT", 10); got != 1234 {
		t.Fatalf("envIntOrDefault = %d, want 1234", got)
	}
	for _, value := range []string{"", "invalid", "0", "-1"} {
		t.Setenv("TEST_PORT", value)
		if got := envIntOrDefault("TEST_PORT", 10); got != 10 {
			t.Fatalf("envIntOrDefault(%q) = %d, want 10", value, got)
		}
	}
}
