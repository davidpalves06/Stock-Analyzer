package main

import (
	"log"
	"log/slog"
	"net/http"
	"time"

	"StockAnalyzer/internal/client"
	"StockAnalyzer/internal/handler"
	"StockAnalyzer/internal/logger"
	"StockAnalyzer/internal/service"
)

func main() {

	jsonLogger := logger.New()
	slog.SetDefault(jsonLogger)

	// Initialize AlphaVantage client
	avClient := client.NewAlphaVantageClient("demo")

	// Initialize service with dependencies
	companyService := service.NewCompanyService(avClient)

	// Initialize handlers with dependencies
	h := handler.New(companyService)

	mux := http.NewServeMux()

	// Register routes
	mux.HandleFunc("GET /", h.HelloHandler)
	mux.HandleFunc("GET /income-statement/{ticker}", h.IncomeStatementHandler)
	mux.HandleFunc("GET /balance-sheet/{ticker}", h.BalanceSheetHandler)
	mux.HandleFunc("GET /cash-flow/{ticker}", h.CashFlowHandler)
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
