package config

import (
	"os"
)

type Config struct {
	AlphaVantage AlphaVantageConfig
}

type AlphaVantageConfig struct {
	Host   string
	APIKey string
}

func Load() *Config {
	host := os.Getenv("ALPHAVANTAGE_HOST")
	if host == "" {
		host = "https://www.alphavantage.co/query"
	}

	apiKey := os.Getenv("ALPHAVANTAGE_APIKEY")
	if apiKey == "" {
		apiKey = "demo"
	}

	return &Config{
		AlphaVantage: AlphaVantageConfig{
			Host:   host,
			APIKey: apiKey,
		},
	}
}
