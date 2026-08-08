package model

// CompanyEarnings contains the three financial datasets used to evaluate a
// company's earnings.
type CompanyEarnings struct {
	IncomeStatement IncomeStatement `json:"income_statement"`
	BalanceSheet    BalanceSheet    `json:"balance_sheet"`
	CashFlow        CashFlow        `json:"cash_flow"`
}
