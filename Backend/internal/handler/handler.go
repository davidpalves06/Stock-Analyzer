package handler

import (
	"StockAnalyzer/internal/service"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
)

// Handler holds dependencies for HTTP handlers
type Handler struct {
	CompanyService   *service.CompanyService
	ValuationService *service.ValuationService
}

// New creates a new Handler with the given dependencies.
func New(companyService *service.CompanyService, valuationService *service.ValuationService) (*Handler, error) {
	if companyService == nil {
		return nil, fmt.Errorf("company service is required")
	}
	if valuationService == nil {
		return nil, fmt.Errorf("valuation service is required")
	}
	return &Handler{
		CompanyService:   companyService,
		ValuationService: valuationService,
	}, nil
}

// DCFHandler calculates a projected DCF share price.
func (h *Handler) DCFHandler(w http.ResponseWriter, r *http.Request) {
	var request service.DCFRequest
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "invalid DCF request payload", http.StatusBadRequest)
		return
	}

	response, err := h.ValuationService.CalculateDCF(request)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, response)
}

// EarningsHandler returns the income statement, balance sheet, and cash flow
// of a company given its ticker.
func (h *Handler) EarningsHandler(w http.ResponseWriter, r *http.Request) {
	ticker := r.PathValue("ticker")
	slog.Info("handling earnings request", "ticker", ticker)

	if ticker == "" {
		slog.Debug("missing ticker parameter")
		http.Error(w, "missing ticker parameter", http.StatusBadRequest)
		return
	}

	slog.Debug("fetching company earnings from company service", "ticker", ticker)
	earnings, err := h.CompanyService.GetAndSaveEarnings(ticker)
	if err != nil {
		slog.Error("failed to fetch company earnings", "ticker", ticker, "error", err)
		http.Error(w, fmt.Sprintf("failed to get company earnings: %v", err), http.StatusInternalServerError)
		return
	}

	slog.Debug("writing company earnings response", "ticker", ticker)
	writeJSON(w, earnings)
}

// DetailedCompanyHandler returns the overview and financial statements of a company.
func (h *Handler) DetailedCompanyHandler(w http.ResponseWriter, r *http.Request) {
	ticker := r.PathValue("ticker")
	slog.Info("handling detailed company request", "ticker", ticker)

	if ticker == "" {
		slog.Debug("missing ticker parameter")
		http.Error(w, "missing ticker parameter", http.StatusBadRequest)
		return
	}

	slog.Debug("fetching detailed company data from company service", "ticker", ticker)
	company, err := h.CompanyService.GetDetailedCompany(ticker)
	if err != nil {
		slog.Error("failed to fetch detailed company data", "ticker", ticker, "error", err)
		http.Error(w, fmt.Sprintf("failed to get detailed company data: %v", err), http.StatusInternalServerError)
		return
	}
	slog.Debug("writing detailed company response", "ticker", ticker)
	writeJSON(w, company)
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(value)
}

// TradableCompaniesHandler calls the CompanyService to get the list of tradable companies
func (h *Handler) TradableCompaniesHandler(w http.ResponseWriter, r *http.Request) {
	tickerFilter := r.URL.Query().Get("ticker")
	maxResults := 0
	maxResultsParam := r.URL.Query().Get("maxResults")
	if maxResultsParam != "" {
		parsedMaxResults, err := strconv.Atoi(maxResultsParam)
		if err != nil || parsedMaxResults <= 0 {
			http.Error(w, "maxResults must be a positive integer", http.StatusBadRequest)
			return
		}
		maxResults = parsedMaxResults
	}
	slog.Info("handling tradable companies request", "tickerFilter", tickerFilter, "maxResults", maxResults)

	slog.Debug("fetching tradable companies from FMP", "tickerFilter", tickerFilter)
	companies, err := h.CompanyService.GetTradableCompaniesWithLimit(tickerFilter, maxResults)
	if err != nil {
		slog.Error("failed to fetch tradable companies", "tickerFilter", tickerFilter, "error", err)
		http.Error(w, fmt.Sprintf("failed to get tradable companies: %v", err), http.StatusInternalServerError)
		return
	}

	slog.Debug("writing tradable companies response", "count", len(companies), "companies", companies)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(companies)
}
