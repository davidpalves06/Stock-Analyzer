package config

import (
	"log/slog"
	"os"
	"strconv"
	"time"
)

type Config struct {
	AlphaVantage AlphaVantageConfig
	FMP          FMPConfig
	Database     DatabaseConfig
	Server       ServerConfig
	JWT          JWTConfig
}

type AlphaVantageConfig struct {
	Host   string
	APIKey string
}

type FMPConfig struct {
	Host   string
	APIKey string
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
}

type ServerConfig struct {
	Address string
}

type JWTConfig struct {
	Secret     string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

func Load() *Config {
	alphaVantageHost := os.Getenv("ALPHAVANTAGE_HOST")
	if alphaVantageHost == "" {
		slog.Error("No alpha vantage host configured", "host", alphaVantageHost)
		os.Exit(1)
	}

	apiKey := os.Getenv("ALPHAVANTAGE_APIKEY")
	if apiKey == "" {
		slog.Error("No alpha vantage key configured", "key", apiKey)
		os.Exit(1)
	}

	fmpHost := os.Getenv("FMP_HOST")
	if fmpHost == "" {
		slog.Error("No FMP host configured", "host", fmpHost)
		os.Exit(1)
	}

	fmpAPIKey := os.Getenv("FMP_APIKEY")
	if fmpAPIKey == "" {
		slog.Error("No FMP key configured", "key", fmpAPIKey)
		os.Exit(1)
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		slog.Error("No JWT secret configured", "key", jwtSecret)
		os.Exit(1)
	}

	return &Config{
		AlphaVantage: AlphaVantageConfig{
			Host:   alphaVantageHost,
			APIKey: apiKey,
		},
		FMP: FMPConfig{
			Host:   fmpHost,
			APIKey: fmpAPIKey,
		},
		Database: DatabaseConfig{
			Host:     envOrDefault("POSTGRES_HOST", "localhost"),
			Port:     envIntOrDefault("POSTGRES_PORT", 5432),
			User:     envOrDefault("POSTGRES_USER", "stockanalyzer"),
			Password: envOrDefault("POSTGRES_PASSWORD", "stockanalyzer"),
			Name:     envOrDefault("POSTGRES_DB", "stockanalyzer"),
			SSLMode:  envOrDefault("POSTGRES_SSLMODE", "disable"),
		},
		Server: ServerConfig{
			Address: envOrDefault("SERVER_ADDRESS", ":8080"),
		},
		JWT: JWTConfig{
			Secret:     jwtSecret,
			AccessTTL:  time.Duration(envIntOrDefault("JWT_ACCESS_TTL_MINUTES", 15)) * time.Minute,
			RefreshTTL: time.Duration(envIntOrDefault("JWT_REFRESH_TTL_DAYS", 7)) * 24 * time.Hour,
		},
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envIntOrDefault(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		slog.Warn("invalid integer environment variable, using default", "key", key, "value", value, "default", fallback)
		return fallback
	}
	return parsed
}
