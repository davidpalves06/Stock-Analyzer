package service

import (
	"StockAnalyzer/internal/client"
	"StockAnalyzer/internal/model"
	"encoding/json"
	"fmt"
	"time"
)

// DetailedCompany contains the four AlphaVantage datasets for a company.
type DetailedCompany struct {
	Overview          *model.CompanyOverview `json:"overview"`
	IncomeStatement   *model.IncomeStatement `json:"income_statement"`
	BalanceSheet      *model.BalanceSheet    `json:"balance_sheet"`
	CashFlow          *model.CashFlow        `json:"cash_flow"`
	OverviewUpdatedAt *time.Time             `json:"overview_updated_at"`
	EarningsUpdatedAt *time.Time             `json:"earnings_updated_at"`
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

// CompanyService handles business logic related to companies.
type CompanyService struct {
	avClient  *client.AlphaVantageClient
	fmpClient *client.FMPClient
}

// NewCompanyService creates a new CompanyService
func NewCompanyService(avClient *client.AlphaVantageClient, fmpClient *client.FMPClient) *CompanyService {
	return &CompanyService{
		avClient:  avClient,
		fmpClient: fmpClient,
	}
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

// GetCompanyOverview fetches and parses the overview of a company from AlphaVantage.
func (service *CompanyService) GetCompanyOverview(ticker string) (model.CompanyOverview, error) {
	data, err := service.avClient.Call("OVERVIEW", map[string]string{"symbol": ticker})
	if err != nil {
		return model.CompanyOverview{}, err
	}

	var overview model.CompanyOverview
	if err := json.Unmarshal(data, &overview); err != nil {
		return model.CompanyOverview{}, fmt.Errorf("failed to parse company overview: %w", err)
	}

	return overview, nil
}

// GetDetailedCompany fetches all available company datasets from AlphaVantage.
func (service *CompanyService) GetDetailedCompany(ticker string) (DetailedCompany, error) {
	overview, err := service.GetCompanyOverview(ticker)
	if err != nil {
		return DetailedCompany{}, fmt.Errorf("failed to fetch company overview: %w", err)
	}

	incomeStatement, err := service.GetIncomeStatement(ticker)
	if err != nil {
		return DetailedCompany{}, fmt.Errorf("failed to fetch income statement: %w", err)
	}

	balanceSheet, err := service.GetBalanceSheet(ticker)
	if err != nil {
		return DetailedCompany{}, fmt.Errorf("failed to fetch balance sheet: %w", err)
	}

	cashFlow, err := service.GetCashFlow(ticker)
	if err != nil {
		return DetailedCompany{}, fmt.Errorf("failed to fetch cash flow: %w", err)
	}

	return DetailedCompany{
		Overview:        &overview,
		IncomeStatement: &incomeStatement,
		BalanceSheet:    &balanceSheet,
		CashFlow:        &cashFlow,
	}, nil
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
