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
	h := handler.New(companyService, companyStore)

	mux := http.NewServeMux()

	// Register routes
	mux.HandleFunc("GET /companies/{ticker}/detailed", h.DetailedCompanyHandler)
	mux.HandleFunc("GET /companies/{ticker}/income-statement", h.IncomeStatementHandler)
	mux.HandleFunc("GET /companies/{ticker}/balance-sheet", h.BalanceSheetHandler)
	mux.HandleFunc("GET /companies/{ticker}/cash-flow", h.CashFlowHandler)
	mux.HandleFunc("GET /companies/{ticker}/overview", h.CompanyOverviewHandler)
	mux.HandleFunc("GET /tradable-companies", h.TradableCompaniesHandler)

	handler := logger.LoggingMiddleware(mux)

	slog.Info("Starting server on :8080",
		"address", ":8080",
		slog.Time("startTime", time.Now()))

	err := http.ListenAndServe(":8080", handler)
	if err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}

	slog.Info("Server shutdown",
		slog.Time("endTime", time.Now()))
}
