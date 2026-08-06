package service

import (
	"StockAnalyzer/internal/client"
	"StockAnalyzer/internal/model"
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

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

// GetIncomeStatement fetches the income statement of a company from AlphaVantage given its ticker
func (s *CompanyService) GetIncomeStatement(ticker string) ([]byte, error) {
	return s.avClient.Call("INCOME_STATEMENT", map[string]string{"symbol": ticker})
}

// GetBalanceSheet fetches the balance sheet of a company from AlphaVantage given its ticker
func (s *CompanyService) GetBalanceSheet(ticker string) ([]byte, error) {
	return s.avClient.Call("BALANCE_SHEET", map[string]string{"symbol": ticker})
}

// GetCashFlow fetches the cash flow of a company from AlphaVantage given its ticker
func (s *CompanyService) GetCashFlow(ticker string) ([]byte, error) {
	return s.avClient.Call("CASH_FLOW", map[string]string{"symbol": ticker})
}

// GetCompanyOverview fetches the overview of a company from AlphaVantage given its ticker
func (s *CompanyService) GetCompanyOverview(ticker string) ([]byte, error) {
	return s.avClient.Call("OVERVIEW", map[string]string{"symbol": ticker})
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
