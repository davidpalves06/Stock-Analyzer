package service

import (
	"StockAnalyzer/internal/client"
	"StockAnalyzer/internal/model"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"
)

// CompanyDocumentStore persists and retrieves detailed company documents.
type CompanyDocumentStore interface {
	Load(ticker string) ([]byte, error)
	Save(ticker string, document []byte) error
}

// DetailedCompany contains the four AlphaVantage datasets for a company.
type DetailedCompany struct {
	Financials          *model.CompanyFinancials `json:"financials"`
	IncomeStatement     *model.IncomeStatement   `json:"income_statement"`
	BalanceSheet        *model.BalanceSheet      `json:"balance_sheet"`
	CashFlow            *model.CashFlow          `json:"cash_flow"`
	FinancialsUpdatedAt *time.Time               `json:"financials_updated_at"`
	EarningsUpdatedAt   *time.Time               `json:"earnings_updated_at"`
}

// DetailedCompanyResponse combines persisted AlphaVantage data with the
// uncached FMP profile data returned to API consumers.
type DetailedCompanyResponse struct {
	DetailedCompany
	Profile *model.CompanyProfile `json:"profile"`
}

// GetEarnings fetches the income statement, balance sheet, and cash flow of a company.
func (service *CompanyService) GetEarnings(ticker string) (model.CompanyEarnings, error) {
	incomeStatement, err := service.GetIncomeStatement(ticker)
	if err != nil {
		return model.CompanyEarnings{}, fmt.Errorf("failed to fetch income statement: %w", err)
	}

	balanceSheet, err := service.GetBalanceSheet(ticker)
	if err != nil {
		return model.CompanyEarnings{}, fmt.Errorf("failed to fetch balance sheet: %w", err)
	}

	cashFlow, err := service.GetCashFlow(ticker)
	if err != nil {
		return model.CompanyEarnings{}, fmt.Errorf("failed to fetch cash flow: %w", err)
	}

	return model.CompanyEarnings{
		IncomeStatement: incomeStatement,
		BalanceSheet:    balanceSheet,
		CashFlow:        cashFlow,
	}, nil
}

// GetAndSaveEarnings fetches the latest earnings and updates the cached
// detailed company document with them.
func (service *CompanyService) GetAndSaveEarnings(ticker string) (model.CompanyEarnings, error) {
	earnings, err := service.GetEarnings(ticker)
	if err != nil {
		return model.CompanyEarnings{}, err
	}

	company, loadErr := service.loadCompanyDocument(ticker)
	if loadErr != nil && !errors.Is(loadErr, os.ErrNotExist) {
		slog.Warn("failed to read cached company document before updating earnings", "ticker", ticker, "error", loadErr)
	}
	company.IncomeStatement = &earnings.IncomeStatement
	company.BalanceSheet = &earnings.BalanceSheet
	company.CashFlow = &earnings.CashFlow
	company.EarningsUpdatedAt = timePtr(time.Now().UTC())
	if err := service.saveCompanyDocument(ticker, company); err != nil {
		return model.CompanyEarnings{}, err
	}

	return earnings, nil
}

// CompanyService handles business logic related to companies.
type CompanyService struct {
	avClient      *client.AlphaVantageClient
	fmpClient     *client.FMPClient
	documentStore CompanyDocumentStore
}

// NewCompanyService creates a new CompanyService

func NewCompanyService(avClient *client.AlphaVantageClient, fmpClient *client.FMPClient, documentStore CompanyDocumentStore) (*CompanyService, error) {
	if avClient == nil {
		return nil, fmt.Errorf("AlphaVantage client is required")
	}
	if fmpClient == nil {
		return nil, fmt.Errorf("FMP client is required")
	}
	if documentStore == nil {
		return nil, fmt.Errorf("company document store is required")
	}

	return &CompanyService{
		avClient:      avClient,
		fmpClient:     fmpClient,
		documentStore: documentStore,
	}, nil
}

// GetIncomeStatement fetches and parses the income statement of a company from AlphaVantage.
func (service *CompanyService) GetIncomeStatement(ticker string) (model.IncomeStatement, error) {
	data, err := service.avClient.Call("INCOME_STATEMENT", map[string]string{"symbol": ticker})
	if err != nil {
		return model.IncomeStatement{}, err
	}

	var incomeStatement model.IncomeStatement
	if err := json.Unmarshal(data, &incomeStatement); err != nil {
		return model.IncomeStatement{}, fmt.Errorf("failed to parse income statement: %w", err)
	}

	return incomeStatement, nil
}

// GetBalanceSheet fetches and parses the balance sheet of a company from AlphaVantage.
func (service *CompanyService) GetBalanceSheet(ticker string) (model.BalanceSheet, error) {
	data, err := service.avClient.Call("BALANCE_SHEET", map[string]string{"symbol": ticker})
	if err != nil {
		return model.BalanceSheet{}, err
	}

	var balanceSheet model.BalanceSheet
	if err := json.Unmarshal(data, &balanceSheet); err != nil {
		return model.BalanceSheet{}, fmt.Errorf("failed to parse balance sheet: %w", err)
	}

	return balanceSheet, nil
}

// GetCashFlow fetches and parses the cash flow of a company from AlphaVantage.
func (service *CompanyService) GetCashFlow(ticker string) (model.CashFlow, error) {
	data, err := service.avClient.Call("CASH_FLOW", map[string]string{"symbol": ticker})
	if err != nil {
		return model.CashFlow{}, err
	}

	var cashFlow model.CashFlow
	if err := json.Unmarshal(data, &cashFlow); err != nil {
		return model.CashFlow{}, fmt.Errorf("failed to parse cash flow: %w", err)
	}

	return cashFlow, nil
}

// GetCompanyFinancialsOverview fetches and parses the overview of a company from AlphaVantage.
func (service *CompanyService) GetCompanyFinancialsOverview(ticker string) (model.CompanyFinancials, error) {
	data, err := service.avClient.Call("OVERVIEW", map[string]string{"symbol": ticker})
	if err != nil {
		return model.CompanyFinancials{}, err
	}

	var overview model.CompanyFinancials
	if err := json.Unmarshal(data, &overview); err != nil {
		return model.CompanyFinancials{}, fmt.Errorf("failed to parse company overview: %w", err)
	}

	return overview, nil
}

func (service *CompanyService) GetDetailedCompany(ticker string) (DetailedCompanyResponse, error) {
	company, loadErr := service.loadCompanyDocument(ticker)
	if loadErr == nil {
		changed := false
		if company.Financials == nil {
			financials, err := service.GetCompanyFinancialsOverview(ticker)
			if err != nil {
				return DetailedCompanyResponse{}, fmt.Errorf("failed to fetch company overview: %w", err)
			}
			company.Financials = &financials
			company.FinancialsUpdatedAt = timePtr(time.Now().UTC())
			changed = true
		}
		if financialsNeedRefresh(company) {
			if err := service.refreshFinancials(ticker, &company); err != nil {
				return DetailedCompanyResponse{}, err
			}
			changed = true
		}
		if changed {
			if err := service.saveCompanyDocument(ticker, company); err != nil {
				return DetailedCompanyResponse{}, err
			}
		}
		return service.addProfile(ticker, company)
	}
	if !errors.Is(loadErr, os.ErrNotExist) {
		slog.Warn("failed to read cached detailed company document", "ticker", ticker, "error", loadErr)
	}

	financials, err := service.GetCompanyFinancialsOverview(ticker)
	if err != nil {
		return DetailedCompanyResponse{}, fmt.Errorf("failed to fetch company overview: %w", err)
	}
	company = DetailedCompany{Financials: &financials, FinancialsUpdatedAt: timePtr(time.Now().UTC())}
	earnings, err := service.GetEarnings(ticker)
	if err != nil {
		return DetailedCompanyResponse{}, fmt.Errorf("failed to fetch company earnings: %w", err)
	}
	company.IncomeStatement = &earnings.IncomeStatement
	company.BalanceSheet = &earnings.BalanceSheet
	company.CashFlow = &earnings.CashFlow
	company.EarningsUpdatedAt = timePtr(time.Now().UTC())
	if err := service.saveCompanyDocument(ticker, company); err != nil {
		return DetailedCompanyResponse{}, err
	}
	return service.addProfile(ticker, company)
}

func (service *CompanyService) addProfile(ticker string, company DetailedCompany) (DetailedCompanyResponse, error) {
	data, err := service.fmpClient.GetProfile(ticker)
	if err != nil {
		return DetailedCompanyResponse{}, fmt.Errorf("failed to fetch company profile: %w", err)
	}

	var profiles []model.CompanyProfile
	if err := json.Unmarshal(data, &profiles); err != nil {
		return DetailedCompanyResponse{}, fmt.Errorf("failed to parse company profile: %w", err)
	}
	if len(profiles) == 0 {
		return DetailedCompanyResponse{}, fmt.Errorf("company profile not found for ticker %q", ticker)
	}

	return DetailedCompanyResponse{DetailedCompany: company, Profile: &profiles[0]}, nil
}

const financialsCacheDuration = 24 * time.Hour

func financialsNeedRefresh(company DetailedCompany) bool {
	return company.FinancialsUpdatedAt == nil || time.Since(*company.FinancialsUpdatedAt) >= financialsCacheDuration
}

func (service *CompanyService) refreshFinancials(ticker string, company *DetailedCompany) error {
	financials, err := service.GetCompanyFinancialsOverview(ticker)
	if err != nil {
		return err
	}
	company.Financials = &financials
	company.FinancialsUpdatedAt = timePtr(time.Now().UTC())
	return nil
}

func (service *CompanyService) loadCompanyDocument(ticker string) (DetailedCompany, error) {
	if service.documentStore == nil {
		return DetailedCompany{}, fmt.Errorf("company document store is required")
	}
	document, err := service.documentStore.Load(ticker)
	if err != nil {
		return DetailedCompany{}, err
	}
	var company DetailedCompany
	if err := json.Unmarshal(document, &company); err != nil {
		return DetailedCompany{}, fmt.Errorf("decode company document: %w", err)
	}
	return company, nil
}

func (service *CompanyService) saveCompanyDocument(ticker string, company DetailedCompany) error {
	if service.documentStore == nil {
		return fmt.Errorf("company document store is required")
	}
	document, err := json.Marshal(company)
	if err != nil {
		return fmt.Errorf("encode company document: %w", err)
	}
	if err := service.documentStore.Save(ticker, document); err != nil {
		return fmt.Errorf("save company document: %w", err)
	}
	return nil
}

func timePtr(value time.Time) *time.Time {
	return &value
}

// GetTradableCompanies fetches and parses the list of companies matching ticker.
func (service *CompanyService) GetTradableCompanies(tickerFilter string) ([]model.Company, error) {
	return service.GetTradableCompaniesWithLimit(tickerFilter, 0)
}

// GetTradableCompaniesWithLimit searches FMP for companies matching ticker and
// optionally limits the number of results returned by FMP.
func (service *CompanyService) GetTradableCompaniesWithLimit(tickerFilter string, maxResults int) ([]model.Company, error) {
	data, err := service.fmpClient.SearchSymbols(tickerFilter, maxResults)
	if err != nil {
		return nil, fmt.Errorf("failed to search FMP symbols: %w", err)
	}

	var results []fmpCompany
	if err := json.Unmarshal(data, &results); err != nil {
		return nil, fmt.Errorf("failed to parse FMP symbols: %w", err)
	}

	companies := make([]model.Company, 0, len(results))
	for _, result := range results {
		companies = append(companies, model.Company{
			Symbol:   result.Symbol,
			Name:     result.Name,
			Exchange: result.Exchange,
			Currency: result.Currency,
		})
	}

	return companies, nil
}

type fmpCompany struct {
	Symbol           string `json:"symbol"`
	Name             string `json:"name"`
	Exchange         string `json:"exchange"`
	ExchangeFullName string `json:"exchangeFullName"`
	Currency         string `json:"currency"`
}
