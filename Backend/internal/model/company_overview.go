package model

// CompanyFinancials contains the selected fields returned by AlphaVantage's
// OVERVIEW function. AlphaVantage returns these values as strings, including
// numeric values and dates.
type CompanyFinancials struct {
	Revenue                 float64 `json:"Revenue"`
	AverageRevenueGrowthYoY float64 `json:"AverageRevenueGrowthYoY"`
	NetCash                 float64 `json:"NetCash"`
	FCF                     float64 `json:"FCF"`
	FCFMargin               float64 `json:"FCFMargin"`
	AssetType               string  `json:"AssetType"`
	PERatio                 string  `json:"PERatio"`
	PEGRatio                string  `json:"PEGRatio"`
	BookValue               string  `json:"BookValue"`
	DividendPerShare        string  `json:"DividendPerShare"`
	DividendYield           string  `json:"DividendYield"`
	EPS                     string  `json:"EPS"`
	ProfitMargin            string  `json:"ProfitMargin"`
	OperatingMarginTTM      string  `json:"OperatingMarginTTM"`
	ReturnOnAssetsTTM       string  `json:"ReturnOnAssetsTTM"`
	ReturnOnEquityTTM       string  `json:"ReturnOnEquityTTM"`
	AnalystTargetPrice      string  `json:"AnalystTargetPrice"`
	AnalystRatingStrongBuy  string  `json:"AnalystRatingStrongBuy"`
	AnalystRatingBuy        string  `json:"AnalystRatingBuy"`
	AnalystRatingHold       string  `json:"AnalystRatingHold"`
	AnalystRatingSell       string  `json:"AnalystRatingSell"`
	AnalystRatingStrongSell string  `json:"AnalystRatingStrongSell"`
	ForwardPE               string  `json:"ForwardPE"`
	PriceToSalesRatioTTM    string  `json:"PriceToSalesRatioTTM"`
	PriceToBookRatio        string  `json:"PriceToBookRatio"`
	Week52High              string  `json:"52WeekHigh"`
	Week52Low               string  `json:"52WeekLow"`
	MovingAverage50Day      string  `json:"50DayMovingAverage"`
	MovingAverage200Day     string  `json:"200DayMovingAverage"`
	SharesOutstanding       string  `json:"SharesOutstanding"`
	DividendDate            string  `json:"DividendDate"`
	ExDividendDate          string  `json:"ExDividendDate"`
}
