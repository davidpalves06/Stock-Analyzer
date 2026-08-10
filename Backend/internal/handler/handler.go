package handler

import (
	"StockAnalyzer/internal/service"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"
)

// DetailedCompanyStore persists and retrieves detailed company documents.
type DetailedCompanyStore interface {
	Load(ticker string) ([]byte, error)
	Save(ticker string, document []byte) error
}

// TradableCompaniesStore persists and retrieves the complete tradable-company CSV.
type TradableCompaniesStore interface {
	Load() ([]byte, error)
	Save(document []byte) error
}

// Handler holds dependencies for HTTP handlers
type Handler struct {
	CompanyService *service.CompanyService
	CompanyStore   DetailedCompanyStore
	TradableStore  TradableCompaniesStore
}

// New creates a new Handler with the given dependencies.
func New(companyService *service.CompanyService, companyStore DetailedCompanyStore, tradableStore TradableCompaniesStore) (*Handler, error) {
	if companyService == nil {
		return nil, fmt.Errorf("company service is required")
	}
	if companyStore == nil {
		return nil, fmt.Errorf("company store is required")
	}
	if tradableStore == nil {
		return nil, fmt.Errorf("tradable companies store is required")
	}

	return &Handler{
		CompanyService: companyService,
		CompanyStore:   companyStore,
		TradableStore:  tradableStore,
	}, nil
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
	earnings, err := h.CompanyService.GetEarnings(ticker)
	if err != nil {
		slog.Error("failed to fetch company earnings", "ticker", ticker, "error", err)
		http.Error(w, fmt.Sprintf("failed to get company earnings: %v", err), http.StatusInternalServerError)
		return
	}

	cached, loadErr := h.CompanyStore.Load(ticker)
	var company service.DetailedCompany
	if loadErr == nil {
		if err := json.Unmarshal(cached, &company); err != nil {
			slog.Warn("failed to unmarshal cached company document", "ticker", ticker, "error", err)
		}
	} else {
		if !errors.Is(loadErr, os.ErrNotExist) {
			slog.Warn("failed to read cached company document before updating earnings", "ticker", ticker, "error", loadErr)
		}
	}

	company.IncomeStatement = &earnings.IncomeStatement
	company.BalanceSheet = &earnings.BalanceSheet
	company.CashFlow = &earnings.CashFlow
	earningsUpdatedAt := time.Now().UTC()
	company.EarningsUpdatedAt = &earningsUpdatedAt
	if err := h.saveCompanyDocument(ticker, company); err != nil {
		slog.Error("failed to save company document", "ticker", ticker, "error", err)
		http.Error(w, fmt.Sprintf("failed to save company document: %v", err), http.StatusInternalServerError)
		return
	}

	slog.Debug("writing company earnings response", "ticker", ticker)
	writeJSON(w, earnings)
}

// OverviewHandler fetches fresh overview data and updates the cached company document.
func (h *Handler) OverviewHandler(w http.ResponseWriter, r *http.Request) {
	ticker := r.PathValue("ticker")
	slog.Info("handling company overview request", "ticker", ticker)

	if ticker == "" {
		slog.Debug("missing ticker parameter")
		http.Error(w, "missing ticker parameter", http.StatusBadRequest)
		return
	}

	overview, err := h.CompanyService.GetCompanyOverview(ticker)
	if err != nil {
		slog.Error("failed to fetch company overview", "ticker", ticker, "error", err)
		http.Error(w, fmt.Sprintf("failed to get company overview: %v", err), http.StatusInternalServerError)
		return
	}

	var company service.DetailedCompany
	cached, loadErr := h.CompanyStore.Load(ticker)
	if loadErr == nil {
		if err := json.Unmarshal(cached, &company); err != nil {
			slog.Warn("failed to unmarshal cached company document", "ticker", ticker, "error", err)
		}
	} else if !errors.Is(loadErr, os.ErrNotExist) {
		slog.Warn("failed to read cached company document before updating overview", "ticker", ticker, "error", loadErr)
	}

	company.Overview = &overview
	overviewUpdatedAt := time.Now().UTC()
	company.OverviewUpdatedAt = &overviewUpdatedAt
	if err := h.saveCompanyDocument(ticker, company); err != nil {
		slog.Error("failed to save company document", "ticker", ticker, "error", err)
		http.Error(w, fmt.Sprintf("failed to save company document: %v", err), http.StatusInternalServerError)
		return
	}

	slog.Debug("writing company overview response", "ticker", ticker)
	writeJSON(w, overview)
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

	cached, err := h.CompanyStore.Load(ticker)
	if err == nil {
		var company service.DetailedCompany
		unmarshalErr := json.Unmarshal(cached, &company)
		if unmarshalErr == nil && company.Overview != nil {
			slog.Debug("serving detailed company data from file", "ticker", ticker)
			writeJSON(w, company)
			return
		}
		if unmarshalErr != nil {
			slog.Warn("ignoring invalid cached detailed company document", "ticker", ticker, "error", unmarshalErr)
		} else {
			slog.Debug("cached company document has no overview; fetching overview", "ticker", ticker)
			overview, err := h.CompanyService.GetCompanyOverview(ticker)
			if err != nil {
				slog.Error("failed to fetch company overview for cached company", "ticker", ticker, "error", err)
				http.Error(w, fmt.Sprintf("failed to get company overview: %v", err), http.StatusInternalServerError)
				return
			}

			company.Overview = &overview
			overviewUpdatedAt := time.Now().UTC()
			company.OverviewUpdatedAt = &overviewUpdatedAt
			if err := h.saveCompanyDocument(ticker, company); err != nil {
				slog.Error("failed to save detailed company data", "ticker", ticker, "error", err)
				http.Error(w, fmt.Sprintf("failed to save detailed company data: %v", err), http.StatusInternalServerError)
				return
			}
			writeJSON(w, company)
			return
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		slog.Warn("failed to read cached detailed company document", "ticker", ticker, "error", err)
	}

	slog.Debug("fetching detailed company data from company service", "ticker", ticker)
	company, err := h.CompanyService.GetDetailedCompany(ticker)
	if err != nil {
		slog.Error("failed to fetch detailed company data", "ticker", ticker, "error", err)
		http.Error(w, fmt.Sprintf("failed to get detailed company data: %v", err), http.StatusInternalServerError)
		return
	}
	overviewUpdatedAt := time.Now().UTC()
	earningsUpdatedAt := overviewUpdatedAt
	company.OverviewUpdatedAt = &overviewUpdatedAt
	company.EarningsUpdatedAt = &earningsUpdatedAt

	if err := h.saveCompanyDocument(ticker, company); err != nil {
		slog.Error("failed to save detailed company data", "ticker", ticker, "error", err)
		http.Error(w, fmt.Sprintf("failed to save detailed company data: %v", err), http.StatusInternalServerError)
		return
	}

	slog.Debug("writing detailed company response", "ticker", ticker)
	writeJSON(w, company)
}

func (h *Handler) saveCompanyDocument(ticker string, company service.DetailedCompany) error {
	document, err := json.Marshal(company)
	if err != nil {
		return fmt.Errorf("encode company document: %w", err)
	}
	if err := h.CompanyStore.Save(ticker, document); err != nil {
		return fmt.Errorf("save company document: %w", err)
	}
	return nil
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

	slog.Debug("loading tradable companies", "tickerFilter", tickerFilter)
	data, err := h.TradableStore.Load()
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			slog.Warn("failed to read tradable companies cache", "error", err)
		}

		slog.Debug("fetching tradable companies from company service", "tickerFilter", tickerFilter)
		data, err = h.CompanyService.FetchTradableCompaniesCSV()
		if err != nil {
			slog.Error("failed to fetch tradable companies", "tickerFilter", tickerFilter, "error", err)
			http.Error(w, fmt.Sprintf("failed to get tradable companies: %v", err), http.StatusInternalServerError)
			return
		}
		if err := h.TradableStore.Save(data); err != nil {
			slog.Error("failed to save tradable companies cache", "error", err)
			http.Error(w, fmt.Sprintf("failed to save tradable companies: %v", err), http.StatusInternalServerError)
			return
		}
	}

	companies, err := h.CompanyService.GetTradableCompaniesFromCSVWithLimit(data, tickerFilter, maxResults)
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
