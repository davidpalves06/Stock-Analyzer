package service

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"StockAnalyzer/internal/client"
	"StockAnalyzer/internal/model"
	"StockAnalyzer/internal/storage"
)

func TestParseFinancialValue(t *testing.T) {
	tests := []struct {
		value string
		want  float64
		err   bool
	}{
		{value: "12.5", want: 12.5},
		{value: "None"},
		{value: ""},
		{value: "bad", err: true},
	}
	for _, test := range tests {
		got, err := parseFinancialValue("revenue", test.value)
		if test.err {
			if err == nil {
				t.Fatalf("parseFinancialValue(%q) expected error", test.value)
			}
			continue
		}
		if err != nil || got != test.want {
			t.Fatalf("parseFinancialValue(%q) = %v, %v; want %v", test.value, got, err, test.want)
		}
	}
}

func TestCompanyServiceHelpers(t *testing.T) {
	income := []model.IncomeStatementReport{
		{FiscalDateEnding: "2022", TotalRevenue: "100"},
		{FiscalDateEnding: "2023", TotalRevenue: "150"},
		{FiscalDateEnding: "2024", TotalRevenue: "200"},
	}
	ordered := latestAnnualIncomeReports(income)
	if ordered[0].FiscalDateEnding != "2024" {
		t.Fatalf("latest annual report = %q", ordered[0].FiscalDateEnding)
	}
	if reports := latestIncomeReports(&model.IncomeStatement{QuarterlyReports: income}); len(reports) != 3 {
		t.Fatalf("latest income reports length = %d", len(reports))
	}
	if reports := latestIncomeReports(&model.IncomeStatement{AnnualReports: income}); len(reports) != 1 {
		t.Fatalf("latest annual income reports length = %d", len(reports))
	}

	revenue, err := sumIncomeRevenue(income)
	if err != nil || revenue != 450 {
		t.Fatalf("sumIncomeRevenue = %v, %v", revenue, err)
	}
	growth, err := calculateAverageRevenueGrowth(ordered)
	if err != nil || growth <= 0 {
		t.Fatalf("calculateAverageRevenueGrowth = %v, %v", growth, err)
	}

	cashReports := []model.CashFlowReport{
		{FiscalDateEnding: "2023", OperatingCashflow: "100", CapitalExpenditures: "20"},
		{FiscalDateEnding: "2024", OperatingCashflow: "200", CapitalExpenditures: "30"},
	}
	operating, capex, err := sumCashFlow(cashReports)
	if err != nil || operating != 300 || capex != 50 {
		t.Fatalf("sumCashFlow = %v, %v, %v", operating, capex, err)
	}
	if reports := latestCashFlowReports(&model.CashFlow{QuarterlyReports: cashReports}); len(reports) != 2 {
		t.Fatalf("latest cash flow reports length = %d", len(reports))
	}
	if report := latestBalanceSheetReport(&model.BalanceSheet{AnnualReports: []model.BalanceSheetReport{{FiscalDateEnding: "2024"}}}); report.FiscalDateEnding != "2024" {
		t.Fatalf("latest balance sheet report = %q", report.FiscalDateEnding)
	}
}

func TestCompanyServiceValidationAndRefresh(t *testing.T) {
	store := storage.NewCompanyFileStore(t.TempDir())
	av := client.NewAlphaVantageClient("http://alpha", "key")
	fmp := client.NewFMPClient("http://fmp", "key")
	if _, err := NewCompanyService(nil, fmp, store); err == nil {
		t.Fatal("expected AlphaVantage validation error")
	}
	if _, err := NewCompanyService(av, nil, store); err == nil {
		t.Fatal("expected FMP validation error")
	}
	if _, err := NewCompanyService(av, fmp, nil); err == nil {
		t.Fatal("expected store validation error")
	}
	if _, err := NewCompanyService(av, fmp, store); err != nil {
		t.Fatalf("NewCompanyService returned error: %v", err)
	}

	current := DetailedCompany{FinancialsUpdatedAt: timePtr(time.Now())}
	if financialsNeedRefresh(current) {
		t.Fatal("current financials should not need refresh")
	}
	old := DetailedCompany{FinancialsUpdatedAt: timePtr(time.Now().Add(-financialsCacheDuration - time.Minute))}
	if !financialsNeedRefresh(old) {
		t.Fatal("old financials should need refresh")
	}
	if _, _, err := sumCashFlow([]model.CashFlowReport{{OperatingCashflow: "bad"}}); err == nil {
		t.Fatal("expected invalid cash flow error")
	}
	if _, err := calculateAverageRevenueGrowth([]model.IncomeStatementReport{{TotalRevenue: "100"}, {TotalRevenue: "0"}}); err == nil {
		t.Fatal("expected zero previous revenue error")
	}
}

func TestCompanyServiceAPIParsing(t *testing.T) {
	alphaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("function") {
		case "INCOME_STATEMENT":
			_, _ = io.WriteString(w, `{"symbol":"IBM","annualReports":[]}`)
		case "BALANCE_SHEET":
			_, _ = io.WriteString(w, `{"symbol":"IBM","annualReports":[]}`)
		case "CASH_FLOW":
			_, _ = io.WriteString(w, `{"symbol":"IBM","annualReports":[]}`)
		case "OVERVIEW":
			_, _ = io.WriteString(w, `{"symbol":"IBM"}`)
		default:
			http.Error(w, "unknown function", http.StatusBadRequest)
		}
	}))
	defer alphaServer.Close()

	fmpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/search-symbol":
			_, _ = io.WriteString(w, `[{"symbol":"IBM","name":"IBM","exchange":"NYSE","currency":"USD"}]`)
		case "/profile":
			_, _ = io.WriteString(w, `[{"symbol":"IBM","name":"IBM"}]`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer fmpServer.Close()

	companyService, err := NewCompanyService(
		client.NewAlphaVantageClient(alphaServer.URL, "alpha-key"),
		client.NewFMPClient(fmpServer.URL, "fmp-key"),
		storage.NewCompanyFileStore(t.TempDir()),
	)
	if err != nil {
		t.Fatalf("NewCompanyService returned error: %v", err)
	}
	if _, err := companyService.GetIncomeStatement("IBM"); err != nil {
		t.Fatalf("GetIncomeStatement returned error: %v", err)
	}
	if _, err := companyService.GetBalanceSheet("IBM"); err != nil {
		t.Fatalf("GetBalanceSheet returned error: %v", err)
	}
	if _, err := companyService.GetCashFlow("IBM"); err != nil {
		t.Fatalf("GetCashFlow returned error: %v", err)
	}
	if _, err := companyService.GetCompanyFinancialsOverview("IBM"); err != nil {
		t.Fatalf("GetCompanyFinancialsOverview returned error: %v", err)
	}
	companies, err := companyService.GetTradableCompaniesWithLimit("IBM", 5)
	if err != nil || len(companies) != 1 || companies[0].Symbol != "IBM" {
		t.Fatalf("GetTradableCompaniesWithLimit = %+v, %v", companies, err)
	}
	profile, err := companyService.addProfile("IBM", DetailedCompany{})
	if err != nil || profile.Profile == nil || profile.Profile.Symbol != "IBM" {
		t.Fatalf("addProfile = %+v, %v", profile, err)
	}
}
