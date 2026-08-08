package handler

import (
	"StockAnalyzer/internal/service"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
)

// DetailedCompanyStore persists and retrieves detailed company documents.
type DetailedCompanyStore interface {
	Load(ticker string) ([]byte, error)
	Save(ticker string, document []byte) error
}

// Handler holds dependencies for HTTP handlers
type Handler struct {
	CompanyService *service.CompanyService
	CompanyStore   DetailedCompanyStore
}

// New creates a new Handler with the given dependencies.
func New(companyService *service.CompanyService, companyStore DetailedCompanyStore) *Handler {
	return &Handler{
		CompanyService: companyService,
		CompanyStore:   companyStore,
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
	incomeStatement, err := h.CompanyService.GetIncomeStatement(ticker)
	if err != nil {
		slog.Error("failed to fetch income statement", "ticker", ticker, "error", err)
		http.Error(w, fmt.Sprintf("failed to get income statement: %v", err), http.StatusInternalServerError)
		return
	}

	slog.Debug("writing income statement response", "ticker", ticker)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(incomeStatement)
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
	balanceSheet, err := h.CompanyService.GetBalanceSheet(ticker)
	if err != nil {
		slog.Error("failed to fetch balance sheet", "ticker", ticker, "error", err)
		http.Error(w, fmt.Sprintf("failed to get balance sheet: %v", err), http.StatusInternalServerError)
		return
	}

	slog.Debug("writing balance sheet response", "ticker", ticker)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(balanceSheet)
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
	cashFlow, err := h.CompanyService.GetCashFlow(ticker)
	if err != nil {
		slog.Error("failed to fetch cash flow", "ticker", ticker, "error", err)
		http.Error(w, fmt.Sprintf("failed to get cash flow: %v", err), http.StatusInternalServerError)
		return
	}

	slog.Debug("writing cash flow response", "ticker", ticker)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(cashFlow)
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
	overview, err := h.CompanyService.GetCompanyOverview(ticker)
	if err != nil {
		slog.Error("failed to fetch company overview", "ticker", ticker, "error", err)
		http.Error(w, fmt.Sprintf("failed to get company overview: %v", err), http.StatusInternalServerError)
		return
	}

	slog.Debug("writing company overview response", "ticker", ticker)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(overview)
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

	if h.CompanyStore != nil {
		cached, err := h.CompanyStore.Load(ticker)
		if err == nil {
			var company service.DetailedCompany
			if err := json.Unmarshal(cached, &company); err == nil {
				slog.Debug("serving detailed company data from file", "ticker", ticker)
				writeJSON(w, company)
				return
			}
			slog.Warn("ignoring invalid cached detailed company document", "ticker", ticker, "error", err)
		} else if !errors.Is(err, os.ErrNotExist) {
			slog.Warn("failed to read cached detailed company document", "ticker", ticker, "error", err)
		}
	}

	slog.Debug("fetching detailed company data from company service", "ticker", ticker)
	company, err := h.CompanyService.GetDetailedCompany(ticker)
	if err != nil {
		slog.Error("failed to fetch detailed company data", "ticker", ticker, "error", err)
		http.Error(w, fmt.Sprintf("failed to get detailed company data: %v", err), http.StatusInternalServerError)
		return
	}

	if h.CompanyStore != nil {
		document, err := json.Marshal(company)
		if err != nil {
			slog.Error("failed to encode detailed company data", "ticker", ticker, "error", err)
			http.Error(w, fmt.Sprintf("failed to save detailed company data: %v", err), http.StatusInternalServerError)
			return
		}
		if err := h.CompanyStore.Save(ticker, document); err != nil {
			slog.Error("failed to save detailed company data", "ticker", ticker, "error", err)
			http.Error(w, fmt.Sprintf("failed to save detailed company data: %v", err), http.StatusInternalServerError)
			return
		}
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
