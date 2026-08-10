package service

import (
	"StockAnalyzer/internal/client"
	"StockAnalyzer/internal/model"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strings"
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

// CompanyService handles business logic related to companies
type CompanyService struct {
	avClient *client.AlphaVantageClient
}

// NewCompanyService creates a new CompanyService
func NewCompanyService(avClient *client.AlphaVantageClient) *CompanyService {
	return &CompanyService{
		avClient: avClient,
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

// GetTradableCompanies fetches and parses the list of tradable companies, optionally filtering by ticker
func (service *CompanyService) GetTradableCompanies(tickerFilter string) ([]model.Company, error) {
	data, err := service.FetchTradableCompaniesCSV()
	if err != nil {
		return nil, err
	}

	return service.GetTradableCompaniesFromCSV(data, tickerFilter)
}

// FetchTradableCompaniesCSV fetches the complete tradable-company CSV from AlphaVantage.
func (service *CompanyService) FetchTradableCompaniesCSV() ([]byte, error) {
	data, err := service.avClient.Call("LISTING_STATUS", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to call AlphaVantage: %w", err)
	}
	return data, nil
}

// GetTradableCompaniesFromCSV parses and filters a cached tradable-company CSV.
func (service *CompanyService) GetTradableCompaniesFromCSV(data []byte, tickerFilter string) ([]model.Company, error) {
	return service.GetTradableCompaniesFromCSVWithLimit(data, tickerFilter, 0)
}

// GetTradableCompaniesFromCSVWithLimit parses, filters, and limits a cached
// tradable-company CSV. A maxResults value of zero means no limit.
func (service *CompanyService) GetTradableCompaniesFromCSVWithLimit(data []byte, tickerFilter string, maxResults int) ([]model.Company, error) {

	companies, err := service.parseCompaniesCSV(data)
	if err != nil {
		return nil, err
	}

	if tickerFilter == "" {
		return limitCompanies(companies, maxResults), nil
	}

	tickerFilter = strings.ToUpper(tickerFilter)
	var filtered []model.Company = make([]model.Company, 0, len(companies))
	for _, c := range companies {
		if strings.HasPrefix(strings.ToUpper(c.Symbol), tickerFilter) {
			filtered = append(filtered, c)
		}
	}

	return limitCompanies(filtered, maxResults), nil
}

func limitCompanies(companies []model.Company, maxResults int) []model.Company {
	if maxResults <= 0 || len(companies) <= maxResults {
		return companies
	}
	return companies[:maxResults]
}

func (service *CompanyService) parseCompaniesCSV(data []byte) ([]model.Company, error) {
	reader := csv.NewReader(bytes.NewReader(data))

	// Read header
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV header: %w", err)
	}

	// Map column names to indices
	colMap := make(map[string]int)
	for i, name := range header {
		colMap[name] = i
	}

	requiredCols := []string{"symbol", "name", "exchange", "assetType"}
	indices := make(map[string]int)
	for _, col := range requiredCols {
		idx, ok := colMap[col]
		if !ok {
			return nil, fmt.Errorf("required column %s not found", col)
		}
		indices[col] = idx
	}

	var companies []model.Company
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read CSV record: %w", err)
		}

		company := model.Company{
			Symbol:    record[indices["symbol"]],
			Name:      record[indices["name"]],
			Exchange:  record[indices["exchange"]],
			AssetType: record[indices["assetType"]],
		}
		companies = append(companies, company)
	}

	return companies, nil
}
