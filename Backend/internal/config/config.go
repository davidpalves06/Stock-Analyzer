package config

import (
	"log/slog"
	"os"
)

type Config struct {
	AlphaVantage AlphaVantageConfig
	FMP          FMPConfig
}

type AlphaVantageConfig struct {
	Host   string
	APIKey string
}

type FMPConfig struct {
	Host   string
	APIKey string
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

	return &Config{
		AlphaVantage: AlphaVantageConfig{
			Host:   alphaVantageHost,
			APIKey: apiKey,
		},
		FMP: FMPConfig{
			Host:   fmpHost,
			APIKey: fmpAPIKey,
		},
	}
}
