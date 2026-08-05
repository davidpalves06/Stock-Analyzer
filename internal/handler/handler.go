package handler

import (
	"StockAnalyzer/internal/service"
	"encoding/json"
	"fmt"
	"net/http"
)

// Handler holds dependencies for HTTP handlers
type Handler struct {
	CompanyService *service.CompanyService
}

// New creates a new Handler with the given dependencies
func New(companyService *service.CompanyService) *Handler {
	return &Handler{
		CompanyService: companyService,
	}
}

// HelloHandler handles GET requests and returns "Hello World"
func (h *Handler) HelloHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Hello World"))
}

// IncomeStatementHandler returns the income statement of a company given its ticker
func (h *Handler) IncomeStatementHandler(w http.ResponseWriter, r *http.Request) {
	ticker := r.PathValue("ticker")
	if ticker == "" {
		http.Error(w, "missing ticker parameter", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprintf(w, "Income Statement for ticker %s", ticker)
}

// BalanceSheetHandler returns the balance sheet of a company given its ticker
func (h *Handler) BalanceSheetHandler(w http.ResponseWriter, r *http.Request) {
	ticker := r.PathValue("ticker")
	if ticker == "" {
		http.Error(w, "missing ticker parameter", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprintf(w, "Balance Sheet for ticker %s", ticker)
}

// CashFlowHandler returns the cash flow of a company given its ticker
func (h *Handler) CashFlowHandler(w http.ResponseWriter, r *http.Request) {
	ticker := r.PathValue("ticker")
	if ticker == "" {
		http.Error(w, "missing ticker parameter", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprintf(w, "Cash Flow for ticker %s", ticker)
}

// TradableCompaniesHandler calls the CompanyService to get the list of tradable companies
func (h *Handler) TradableCompaniesHandler(w http.ResponseWriter, r *http.Request) {
	tickerFilter := r.URL.Query().Get("ticker")
	companies, err := h.CompanyService.GetTradableCompanies(tickerFilter)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to get tradable companies: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(companies)
}
