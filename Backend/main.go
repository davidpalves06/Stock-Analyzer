package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"StockAnalyzer/internal/client"
	"StockAnalyzer/internal/config"
	"StockAnalyzer/internal/database"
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
	avClient := client.NewAlphaVantageClient(cfg.AlphaVantage.Host, cfg.AlphaVantage.APIKey)
	fmpClient := client.NewFMPClient(cfg.FMP.Host, cfg.FMP.APIKey)
	databaseConnection, err := database.NewPostgres(context.Background(), cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}
	defer databaseConnection.Close()
	companyStore := storage.NewCompanyFileStore("companies")

	// Initialize service with dependencies
	companyService, err := service.NewCompanyService(avClient, fmpClient, companyStore)
	if err != nil {
		log.Fatalf("Failed to initialize company service: %v", err)
	}
	valuationService := service.NewValuationService()

	// Initialize handlers with dependencies
	h, err := handler.New(companyService, valuationService)
	if err != nil {
		log.Fatalf("Failed to initialize handlers: %v", err)
	}

	mux := http.NewServeMux()

	// Register routes
	mux.HandleFunc("POST /company/{ticker}/earnings", h.EarningsHandler)
	mux.HandleFunc("GET /company/{ticker}/detailed", h.DetailedCompanyHandler)
	mux.HandleFunc("GET /tradable-companies", h.TradableCompaniesHandler)
	mux.HandleFunc("POST /valuation-models/dcf", h.DCFHandler)

	handler := logger.LoggingMiddleware(middleware.CORSMiddleware(mux))

	server := &http.Server{
		Addr:    cfg.Server.Address,
		Handler: handler,
	}

	slog.Info("Starting server",
		"address", cfg.Server.Address,
		slog.Time("startTime", time.Now()))

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	signalContext, stopSignal := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignal()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "error", err)
			return
		}
	case <-signalContext.Done():
		slog.Info("shutdown signal received")

		shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownContext); err != nil {
			slog.Error("graceful server shutdown failed", "error", err)
			return
		}
		if err := <-serverErrors; err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server stopped with an error", "error", err)
			return
		}
	}

	slog.Info("Server shutdown",
		slog.Time("endTime", time.Now()))
}
