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
func (s *CompanyService) GetEarnings(ticker string) (model.CompanyEarnings, error) {
	incomeStatement, err := s.GetIncomeStatement(ticker)
	if err != nil {
		return model.CompanyEarnings{}, fmt.Errorf("failed to fetch income statement: %w", err)
	}

	balanceSheet, err := s.GetBalanceSheet(ticker)
	if err != nil {
		return model.CompanyEarnings{}, fmt.Errorf("failed to fetch balance sheet: %w", err)
	}

	cashFlow, err := s.GetCashFlow(ticker)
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
func (s *CompanyService) GetIncomeStatement(ticker string) (model.IncomeStatement, error) {
	data, err := s.avClient.Call("INCOME_STATEMENT", map[string]string{"symbol": ticker})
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
func (s *CompanyService) GetBalanceSheet(ticker string) (model.BalanceSheet, error) {
	data, err := s.avClient.Call("BALANCE_SHEET", map[string]string{"symbol": ticker})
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
func (s *CompanyService) GetCashFlow(ticker string) (model.CashFlow, error) {
	data, err := s.avClient.Call("CASH_FLOW", map[string]string{"symbol": ticker})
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
func (s *CompanyService) GetCompanyOverview(ticker string) (model.CompanyOverview, error) {
	data, err := s.avClient.Call("OVERVIEW", map[string]string{"symbol": ticker})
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
func (s *CompanyService) GetDetailedCompany(ticker string) (DetailedCompany, error) {
	overview, err := s.GetCompanyOverview(ticker)
	if err != nil {
		return DetailedCompany{}, fmt.Errorf("failed to fetch company overview: %w", err)
	}

	incomeStatement, err := s.GetIncomeStatement(ticker)
	if err != nil {
		return DetailedCompany{}, fmt.Errorf("failed to fetch income statement: %w", err)
	}

	balanceSheet, err := s.GetBalanceSheet(ticker)
	if err != nil {
		return DetailedCompany{}, fmt.Errorf("failed to fetch balance sheet: %w", err)
	}

	cashFlow, err := s.GetCashFlow(ticker)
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
func (s *CompanyService) GetTradableCompanies(tickerFilter string) ([]model.Company, error) {
	data, err := s.avClient.Call("LISTING_STATUS", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to call AlphaVantage: %w", err)
	}

	companies, err := s.parseCompaniesCSV(data)
	if err != nil {
		return nil, err
	}

	if tickerFilter == "" {
		return companies, nil
	}

	tickerFilter = strings.ToUpper(tickerFilter)
	var filtered []model.Company
	for _, c := range companies {
		if strings.Contains(strings.ToUpper(c.Symbol), tickerFilter) {
			filtered = append(filtered, c)
		}
	}

	return filtered, nil
}

func (s *CompanyService) parseCompaniesCSV(data []byte) ([]model.Company, error) {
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
