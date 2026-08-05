package main

import (
	"log"
	"net/http"

	"StockAnalyzer/internal/client"
	"StockAnalyzer/internal/handler"
	"StockAnalyzer/internal/service"
)

func main() {
	// Initialize AlphaVantage client
	avClient := client.NewAlphaVantageClient("demo")

	// Initialize service with dependencies
	companyService := service.NewCompanyService(avClient)

	// Initialize handlers with dependencies
	h := handler.New(companyService)

	// Register routes
	http.HandleFunc("GET /", h.HelloHandler)
	http.HandleFunc("GET /income-statement/{ticker}", h.IncomeStatementHandler)
	http.HandleFunc("GET /balance-sheet/{ticker}", h.BalanceSheetHandler)
	http.HandleFunc("GET /cash-flow/{ticker}", h.CashFlowHandler)
	http.HandleFunc("GET /tradable-companies", h.TradableCompaniesHandler)

	log.Println("Starting server on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
