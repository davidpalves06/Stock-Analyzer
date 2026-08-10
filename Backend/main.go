package main

import (
	"log"
	"log/slog"
	"net/http"
	"time"

	"github.com/joho/godotenv"

	"StockAnalyzer/internal/client"
	"StockAnalyzer/internal/config"
	"StockAnalyzer/internal/handler"
	"StockAnalyzer/internal/logger"
	"StockAnalyzer/internal/middleware"
	"StockAnalyzer/internal/service"
	"StockAnalyzer/internal/storage"
)

func main() {
	// Load .env file for local development
	if err := godotenv.Load(); err != nil {
		slog.Warn("No .env file found, using system environment variables")
	}

	jsonLogger := logger.New()
	slog.SetDefault(jsonLogger)

	// Load configuration from environment variables
	cfg := config.Load()

	// Initialize AlphaVantage client with config
	avClient := client.NewAlphaVantageClient(cfg.AlphaVantage.APIKey)
	avClient.BaseURL = cfg.AlphaVantage.Host

	// Initialize service with dependencies
	companyService := service.NewCompanyService(avClient)

	// Initialize handlers with dependencies
	companyStore := storage.NewCompanyFileStore("companies")
	tradableStore := storage.NewTradableCompaniesFileStore("companies")
	h, err := handler.New(companyService, companyStore, tradableStore)
	if err != nil {
		log.Fatalf("Failed to initialize handlers: %v", err)
	}

	mux := http.NewServeMux()

	// Register routes
	mux.HandleFunc("POST /company/{ticker}/earnings", h.EarningsHandler)
	mux.HandleFunc("POST /company/{ticker}/overview", h.OverviewHandler)
	mux.HandleFunc("GET /company/{ticker}/detailed", h.DetailedCompanyHandler)
	mux.HandleFunc("GET /tradable-companies", h.TradableCompaniesHandler)

	handler := logger.LoggingMiddleware(middleware.CORSMiddleware(mux))

	slog.Info("Starting server on :8080",
		"address", ":8080",
		slog.Time("startTime", time.Now()))

	err = http.ListenAndServe(":8080", handler)
	if err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}

	slog.Info("Server shutdown",
		slog.Time("endTime", time.Now()))
}
