package service

import (
	"StockAnalyzer/internal/client"
	"StockAnalyzer/internal/model"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sort"
	"strconv"
	"strings"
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
		response, err := service.addProfile(ticker, company)
		if err != nil {
			return DetailedCompanyResponse{}, fmt.Errorf("failed to fetch company profile: %w", err)
		}

		return service.addCalculatedFinancials(response)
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
	response, err := service.addProfile(ticker, company)
	if err != nil {
		return DetailedCompanyResponse{}, fmt.Errorf("failed to fetch company profile: %w", err)
	}
	return service.addCalculatedFinancials(response)
}

func (service *CompanyService) addCalculatedFinancials(company DetailedCompanyResponse) (DetailedCompanyResponse, error) {
	if company.Financials == nil {
		return DetailedCompanyResponse{}, fmt.Errorf("financials are required to calculate financials")
	}
	if company.IncomeStatement == nil || (len(company.IncomeStatement.QuarterlyReports) == 0 && len(company.IncomeStatement.AnnualReports) == 0) {
		return DetailedCompanyResponse{}, fmt.Errorf("income statement reports are required to calculate financials")
	}
	annualReports := latestAnnualIncomeReports(company.IncomeStatement.AnnualReports)
	reportsForGrowth := annualReports
	if len(reportsForGrowth) > 5 {
		reportsForGrowth = reportsForGrowth[:5]
	}
	if company.BalanceSheet == nil || (len(company.BalanceSheet.QuarterlyReports) == 0 && len(company.BalanceSheet.AnnualReports) == 0) {
		return DetailedCompanyResponse{}, fmt.Errorf("balance sheet reports are required to calculate financials")
	}
	if company.CashFlow == nil || (len(company.CashFlow.QuarterlyReports) == 0 && len(company.CashFlow.AnnualReports) == 0) {
		return DetailedCompanyResponse{}, fmt.Errorf("cash flow reports are required to calculate financials")
	}

	revenueReports := latestIncomeReports(company.IncomeStatement)
	revenue, err := sumIncomeRevenue(revenueReports)
	if err != nil {
		return DetailedCompanyResponse{}, err
	}
	averageRevenueGrowth, err := calculateAverageRevenueGrowth(reportsForGrowth)
	if err != nil {
		return DetailedCompanyResponse{}, err
	}
	balanceReport := latestBalanceSheetReport(company.BalanceSheet)
	cash, err := parseFinancialValue("cash and cash equivalents", balanceReport.CashAndCashEquivalentsAtCarryingValue)
	if err != nil {
		return DetailedCompanyResponse{}, err
	}
	shortTermInvestments, err := parseFinancialValue("short-term investments", balanceReport.ShortTermInvestments)
	if err != nil {
		return DetailedCompanyResponse{}, err
	}
	shortTermDebt, err := parseFinancialValue("short-term debt", balanceReport.ShortTermDebt)
	if err != nil {
		return DetailedCompanyResponse{}, err
	}
	longTermDebt, err := parseFinancialValue("long-term debt", balanceReport.LongTermDebt)
	if err != nil {
		return DetailedCompanyResponse{}, err
	}
	cashFlowReports := latestCashFlowReports(company.CashFlow)
	operatingCashFlow, capitalExpenditures, err := sumCashFlow(cashFlowReports)
	if err != nil {
		return DetailedCompanyResponse{}, err
	}

	freeCashFlow := operatingCashFlow - capitalExpenditures
	company.Financials.Revenue = revenue
	company.Financials.AverageRevenueGrowthYoY = averageRevenueGrowth
	company.Financials.NetCash = cash + shortTermInvestments - shortTermDebt - longTermDebt
	company.Financials.FCF = freeCashFlow
	if revenue != 0 {
		company.Financials.FCFMargin = freeCashFlow / revenue * 100
	}

	return company, nil
}

func latestAnnualIncomeReports(reports []model.IncomeStatementReport) []model.IncomeStatementReport {
	ordered := append([]model.IncomeStatementReport(nil), reports...)
	sort.SliceStable(ordered, func(i, j int) bool {
		return ordered[i].FiscalDateEnding > ordered[j].FiscalDateEnding
	})
	return ordered
}

func latestIncomeReports(statement *model.IncomeStatement) []model.IncomeStatementReport {
	if len(statement.QuarterlyReports) > 0 {
		reports := append([]model.IncomeStatementReport(nil), statement.QuarterlyReports...)
		sort.SliceStable(reports, func(i, j int) bool { return reports[i].FiscalDateEnding > reports[j].FiscalDateEnding })
		if len(reports) > 4 {
			reports = reports[:4]
		}
		return reports
	}
	reports := latestAnnualIncomeReports(statement.AnnualReports)
	if len(reports) > 1 {
		reports = reports[:1]
	}
	return reports
}

func latestBalanceSheetReport(sheet *model.BalanceSheet) model.BalanceSheetReport {
	if len(sheet.QuarterlyReports) > 0 {
		reports := append([]model.BalanceSheetReport(nil), sheet.QuarterlyReports...)
		sort.SliceStable(reports, func(i, j int) bool { return reports[i].FiscalDateEnding > reports[j].FiscalDateEnding })
		return reports[0]
	}
	reports := append([]model.BalanceSheetReport(nil), sheet.AnnualReports...)
	sort.SliceStable(reports, func(i, j int) bool { return reports[i].FiscalDateEnding > reports[j].FiscalDateEnding })
	return reports[0]
}

func latestCashFlowReports(cashFlow *model.CashFlow) []model.CashFlowReport {
	if len(cashFlow.QuarterlyReports) > 0 {
		reports := append([]model.CashFlowReport(nil), cashFlow.QuarterlyReports...)
		sort.SliceStable(reports, func(i, j int) bool { return reports[i].FiscalDateEnding > reports[j].FiscalDateEnding })
		if len(reports) > 4 {
			reports = reports[:4]
		}
		return reports
	}
	reports := append([]model.CashFlowReport(nil), cashFlow.AnnualReports...)
	sort.SliceStable(reports, func(i, j int) bool { return reports[i].FiscalDateEnding > reports[j].FiscalDateEnding })
	if len(reports) > 1 {
		reports = reports[:1]
	}
	return reports
}

func sumIncomeRevenue(reports []model.IncomeStatementReport) (float64, error) {
	var total float64
	for _, report := range reports {
		value, err := parseFinancialValue("revenue", report.TotalRevenue)
		if err != nil {
			return 0, err
		}
		total += value
	}
	return total, nil
}

func sumCashFlow(reports []model.CashFlowReport) (float64, float64, error) {
	var operatingCashFlow, capitalExpenditures float64
	for _, report := range reports {
		operating, err := parseFinancialValue("operating cash flow", report.OperatingCashflow)
		if err != nil {
			return 0, 0, err
		}
		capex, err := parseFinancialValue("capital expenditures", report.CapitalExpenditures)
		if err != nil {
			return 0, 0, err
		}
		operatingCashFlow += operating
		capitalExpenditures += capex
	}
	return operatingCashFlow, capitalExpenditures, nil
}

func calculateAverageRevenueGrowth(reports []model.IncomeStatementReport) (float64, error) {
	if len(reports) < 2 {
		return 0, nil
	}

	var totalGrowth float64
	for i := 0; i < len(reports)-1; i++ {
		currentRevenue, err := parseFinancialValue("revenue", reports[i].TotalRevenue)
		if err != nil {
			return 0, err
		}
		previousRevenue, err := parseFinancialValue("revenue", reports[i+1].TotalRevenue)
		if err != nil {
			return 0, err
		}
		if previousRevenue == 0 {
			return 0, fmt.Errorf("previous revenue is zero and cannot be used to calculate revenue growth")
		}
		totalGrowth += (currentRevenue/previousRevenue - 1) * 100
	}

	return totalGrowth / float64(len(reports)-1), nil
}

func parseFinancialValue(field, value string) (float64, error) {
	value = strings.TrimSpace(value)
	if value == "" || strings.EqualFold(value, "none") {
		return 0, fmt.Errorf("%s is missing from the latest annual report", field)
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, fmt.Errorf("parse %s %q: %w", field, value, err)
	}
	return parsed, nil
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
