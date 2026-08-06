package handler

import (
	"StockAnalyzer/internal/service"
	"encoding/json"
	"fmt"
	"log/slog"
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

// IncomeStatementHandler returns the income statement of a company given its ticker
func (h *Handler) IncomeStatementHandler(w http.ResponseWriter, r *http.Request) {
	ticker := r.PathValue("ticker")
	slog.Info("handling income statement request", "ticker", ticker)

	if ticker == "" {
		slog.Debug("missing ticker parameter")
		http.Error(w, "missing ticker parameter", http.StatusBadRequest)
		return
	}

	slog.Debug("fetching income statement from company service", "ticker", ticker)
	data, err := h.CompanyService.GetIncomeStatement(ticker)
	if err != nil {
		slog.Error("failed to fetch income statement", "ticker", ticker, "error", err)
		http.Error(w, fmt.Sprintf("failed to get income statement: %v", err), http.StatusInternalServerError)
		return
	}

	slog.Debug("writing income statement response", "ticker", ticker, "response_size", len(data))
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// BalanceSheetHandler returns the balance sheet of a company given its ticker
func (h *Handler) BalanceSheetHandler(w http.ResponseWriter, r *http.Request) {
	ticker := r.PathValue("ticker")
	slog.Info("handling balance sheet request", "ticker", ticker)

	if ticker == "" {
		slog.Debug("missing ticker parameter")
		http.Error(w, "missing ticker parameter", http.StatusBadRequest)
		return
	}

	slog.Debug("fetching balance sheet from company service", "ticker", ticker)
	data, err := h.CompanyService.GetBalanceSheet(ticker)
	if err != nil {
		slog.Error("failed to fetch balance sheet", "ticker", ticker, "error", err)
		http.Error(w, fmt.Sprintf("failed to get balance sheet: %v", err), http.StatusInternalServerError)
		return
	}

	slog.Debug("writing balance sheet response", "ticker", ticker, "response_size", len(data))
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// CashFlowHandler returns the cash flow of a company given its ticker
func (h *Handler) CashFlowHandler(w http.ResponseWriter, r *http.Request) {
	ticker := r.PathValue("ticker")
	slog.Info("handling cash flow request", "ticker", ticker)

	if ticker == "" {
		slog.Debug("missing ticker parameter")
		http.Error(w, "missing ticker parameter", http.StatusBadRequest)
		return
	}

	slog.Debug("fetching cash flow from company service", "ticker", ticker)
	data, err := h.CompanyService.GetCashFlow(ticker)
	if err != nil {
		slog.Error("failed to fetch cash flow", "ticker", ticker, "error", err)
		http.Error(w, fmt.Sprintf("failed to get cash flow: %v", err), http.StatusInternalServerError)
		return
	}

	slog.Debug("writing cash flow response", "ticker", ticker, "response_size", len(data))
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// CompanyOverviewHandler returns the overview of a company given its ticker
func (h *Handler) CompanyOverviewHandler(w http.ResponseWriter, r *http.Request) {
	ticker := r.PathValue("ticker")
	slog.Info("handling company overview request", "ticker", ticker)

	if ticker == "" {
		slog.Debug("missing ticker parameter")
		http.Error(w, "missing ticker parameter", http.StatusBadRequest)
		return
	}

	slog.Debug("fetching company overview from company service", "ticker", ticker)
	data, err := h.CompanyService.GetCompanyOverview(ticker)
	if err != nil {
		slog.Error("failed to fetch company overview", "ticker", ticker, "error", err)
		http.Error(w, fmt.Sprintf("failed to get company overview: %v", err), http.StatusInternalServerError)
		return
	}

	slog.Debug("writing company overview response", "ticker", ticker, "response_size", len(data))
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// TradableCompaniesHandler calls the CompanyService to get the list of tradable companies
func (h *Handler) TradableCompaniesHandler(w http.ResponseWriter, r *http.Request) {
	tickerFilter := r.URL.Query().Get("ticker")
	slog.Info("handling tradable companies request", "tickerFilter", tickerFilter)

	slog.Debug("fetching tradable companies from company service", "tickerFilter", tickerFilter)
	companies, err := h.CompanyService.GetTradableCompanies(tickerFilter)
	if err != nil {
		slog.Error("failed to fetch tradable companies", "tickerFilter", tickerFilter, "error", err)
		http.Error(w, fmt.Sprintf("failed to get tradable companies: %v", err), http.StatusInternalServerError)
		return
	}

	slog.Debug("writing tradable companies response", "count", len(companies))
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(companies)
}
