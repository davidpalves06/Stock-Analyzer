package service

import (
	"fmt"
	"math"
)

// Valuation tiers:
// Tier 1 — Scenario models (bear/base/bull via .../scenarios batch endpoints):
//   DCF, DDM, DNI, Mean P/S, Mean P/E, Mean P/B, Residual Income
// Tier 2 — Point-estimate only (single call, no scenarios):
//   Graham Number

// DCFRequest contains the assumptions used to project a company's future
// terminal-year share price.
type DCFRequest struct {
	Price                     float64 `json:"price"`
	SharesOutstanding         float64 `json:"sharesOutstanding"`
	Revenue                   float64 `json:"revenue"`
	NetCash                   float64 `json:"netCash"`
	ExpectedShareDilution     float64 `json:"expectedShareDilution"`
	YearsToProject            int     `json:"yearsToProject"`
	FCFMarginPrediction       float64 `json:"fcfMarginPrediction"`
	ExpectedRevenueGrowthRate float64 `json:"expectedRevenueGrowthRate"`
	DiscountRate              float64 `json:"discountRate"`
	TerminalGrowthRate        float64 `json:"terminalGrowthRate"`
}

// DCFResponse contains the projected terminal-year values and implied share
// price. Percentages in the request and response are expressed as whole
// percentages, e.g. 10 means 10%.
type DCFResponse struct {
	CurrentPrice               float64         `json:"currentPrice"`
	ProjectedRevenue           float64         `json:"projectedRevenue"`
	ProjectedFCF               float64         `json:"projectedFCF"`
	ProjectedSharesOutstanding float64         `json:"projectedSharesOutstanding"`
	ProjectedEquityValue       float64         `json:"projectedEquityValue"`
	ProjectedSharePrice        float64         `json:"projectedSharePrice"`
	FinalFuturePriceTarget     float64         `json:"finalFuturePriceTarget"`
	PriceTargetCAGR            float64         `json:"priceTargetCAGR"`
	UpsideDownsidePercentage   float64         `json:"upsideDownsidePercentage"`
	PresentValueOfForecast     float64         `json:"presentValueOfForecast"`
	TerminalValue              float64         `json:"terminalValue"`
	PresentValueOfTerminal     float64         `json:"presentValueOfTerminal"`
	FutureValueOfForecast      float64         `json:"futureValueOfForecast"`
	FutureEquityValue          float64         `json:"futureEquityValue"`
	Projections                []DCFProjection `json:"projections"`
}

// DCFProjection contains the intermediate values for one projected year.
type DCFProjection struct {
	Year                   int     `json:"year"`
	Revenue                float64 `json:"revenue"`
	FreeCashFlow           float64 `json:"freeCashFlow"`
	SharesOutstanding      float64 `json:"sharesOutstanding"`
	PresentValueOfCashFlow float64 `json:"presentValueOfCashFlow"`
	FutureValueOfCashFlow  float64 `json:"futureValueOfCashFlow"`
}

// DDMRequest contains the assumptions for a single-stage Dividend Discount Model.
type DDMRequest struct {
	Price              float64 `json:"price"`
	DividendPerShare   float64 `json:"dividendPerShare"`
	DividendGrowthRate float64 `json:"dividendGrowthRate"`
	DiscountRate       float64 `json:"discountRate"`
}

// DDMResponse contains the DDM fair value.
type DDMResponse struct {
	CurrentPrice             float64 `json:"currentPrice"`
	ProjectedDividend        float64 `json:"projectedDividend"`
	FairValuePerShare        float64 `json:"fairValuePerShare"`
	UpsideDownsidePercentage float64 `json:"upsideDownsidePercentage"`
}

// DNIRequest contains the assumptions for a Discounted Net Income model.
// It mirrors DCF but projects net income instead of free cash flow.
type DNIRequest struct {
	Price                     float64 `json:"price"`
	SharesOutstanding         float64 `json:"sharesOutstanding"`
	Revenue                   float64 `json:"revenue"`
	NetCash                   float64 `json:"netCash"`
	ExpectedShareDilution     float64 `json:"expectedShareDilution"`
	YearsToProject            int     `json:"yearsToProject"`
	ExpectedNetMargin         float64 `json:"expectedNetMargin"`
	ExpectedRevenueGrowthRate float64 `json:"expectedRevenueGrowthRate"`
	DiscountRate              float64 `json:"discountRate"`
	TerminalGrowthRate        float64 `json:"terminalGrowthRate"`
}

// DNIResponse contains the projected values for DNI.
type DNIResponse struct {
	CurrentPrice               float64         `json:"currentPrice"`
	ProjectedRevenue           float64         `json:"projectedRevenue"`
	ProjectedNetIncome         float64         `json:"projectedNetIncome"`
	ProjectedSharesOutstanding float64         `json:"projectedSharesOutstanding"`
	ProjectedEquityValue       float64         `json:"projectedEquityValue"`
	ProjectedSharePrice        float64         `json:"projectedSharePrice"`
	FinalFuturePriceTarget     float64         `json:"finalFuturePriceTarget"`
	PriceTargetCAGR            float64         `json:"priceTargetCAGR"`
	UpsideDownsidePercentage   float64         `json:"upsideDownsidePercentage"`
	PresentValueOfForecast     float64         `json:"presentValueOfForecast"`
	TerminalValue              float64         `json:"terminalValue"`
	PresentValueOfTerminal     float64         `json:"presentValueOfTerminal"`
	FutureValueOfForecast      float64         `json:"futureValueOfForecast"`
	FutureEquityValue          float64         `json:"futureEquityValue"`
	Projections                []DNIProjection `json:"projections"`
}

// DNIProjection contains the intermediate values for one projected year.
type DNIProjection struct {
	Year                   int     `json:"year"`
	Revenue                float64 `json:"revenue"`
	NetIncome              float64 `json:"netIncome"`
	SharesOutstanding      float64 `json:"sharesOutstanding"`
	PresentValueOfCashFlow float64 `json:"presentValueOfCashFlow"`
	FutureValueOfCashFlow  float64 `json:"futureValueOfCashFlow"`
}

// MeanPsRequest contains the assumptions for a mean Price-to-Sales valuation.
// It is an undiscounted exit-multiple model.
type MeanPsRequest struct {
	Price                     float64 `json:"price"`
	SharesOutstanding         float64 `json:"sharesOutstanding"`
	Revenue                   float64 `json:"revenue"`
	ExpectedRevenueGrowthRate float64 `json:"expectedRevenueGrowthRate"`
	YearsToProject            int     `json:"yearsToProject"`
	ExpectedShareDilution     float64 `json:"expectedShareDilution"`
	ExpectedPsMultiple        float64 `json:"expectedPsMultiple"`
}

// MeanPsResponse contains the exit-multiple valuation based on P/S.
type MeanPsResponse struct {
	CurrentPrice             float64 `json:"currentPrice"`
	FutureRevenue            float64 `json:"futureRevenue"`
	FutureSharesOutstanding  float64 `json:"futureSharesOutstanding"`
	FutureEquityValue        float64 `json:"futureEquityValue"`
	FuturePriceTarget        float64 `json:"futurePriceTarget"`
	UpsideDownsidePercentage float64 `json:"upsideDownsidePercentage"`
	PriceTargetCAGR          float64 `json:"priceTargetCAGR"`
}

// MeanPeRequest contains the assumptions for a mean Price-to-Earnings valuation.
type MeanPeRequest struct {
	Price                 float64 `json:"price"`
	EPS                   float64 `json:"eps"`
	ExpectedEpsGrowthRate float64 `json:"expectedEpsGrowthRate"`
	YearsToProject        int     `json:"yearsToProject"`
	ExpectedPeMultiple    float64 `json:"expectedPeMultiple"`
}

// MeanPeResponse contains the exit-multiple valuation based on P/E.
type MeanPeResponse struct {
	CurrentPrice             float64 `json:"currentPrice"`
	CurrentEPS               float64 `json:"currentEPS"`
	FutureEPS                float64 `json:"futureEPS"`
	FuturePriceTarget        float64 `json:"futurePriceTarget"`
	UpsideDownsidePercentage float64 `json:"upsideDownsidePercentage"`
	PriceTargetCAGR          float64 `json:"priceTargetCAGR"`
}

// GrahamRequest contains the inputs for the Graham Number.
type GrahamRequest struct {
	Price             float64 `json:"price"`
	EPS               float64 `json:"eps"`
	BookValuePerShare float64 `json:"bookValuePerShare"`
}

// GrahamResponse contains the Graham Number valuation.
type GrahamResponse struct {
	CurrentPrice             float64 `json:"currentPrice"`
	EPS                      float64 `json:"eps"`
	BookValuePerShare        float64 `json:"bookValuePerShare"`
	GrahamNumber             float64 `json:"grahamNumber"`
	UpsideDownsidePercentage float64 `json:"upsideDownsidePercentage"`
}

// MeanPbRequest contains the assumptions for a mean Price-to-Book valuation.
type MeanPbRequest struct {
	Price                  float64 `json:"price"`
	BookValuePerShare      float64 `json:"bookValuePerShare"`
	ExpectedBookGrowthRate float64 `json:"expectedBookGrowthRate"`
	YearsToProject         int     `json:"yearsToProject"`
	ExpectedPbMultiple     float64 `json:"expectedPbMultiple"`
}

// MeanPbResponse contains the exit-multiple valuation based on P/B.
type MeanPbResponse struct {
	CurrentPrice             float64 `json:"currentPrice"`
	CurrentBookValuePerShare float64 `json:"currentBookValuePerShare"`
	FutureBookValuePerShare  float64 `json:"futureBookValuePerShare"`
	FuturePriceTarget        float64 `json:"futurePriceTarget"`
	UpsideDownsidePercentage float64 `json:"upsideDownsidePercentage"`
	PriceTargetCAGR          float64 `json:"priceTargetCAGR"`
}

// ResidualIncomeRequest contains the assumptions for a Residual Income model.
type ResidualIncomeRequest struct {
	Price               float64 `json:"price"`
	BookValuePerShare   float64 `json:"bookValuePerShare"`
	ReturnOnEquity      float64 `json:"returnOnEquity"`
	DividendPayoutRatio float64 `json:"dividendPayoutRatio"`
	CostOfEquity        float64 `json:"costOfEquity"`
	YearsToProject      int     `json:"yearsToProject"`
	TerminalGrowthRate  float64 `json:"terminalGrowthRate"`
}

// ResidualIncomeResponse contains the RIM valuation.
type ResidualIncomeResponse struct {
	CurrentPrice             float64                    `json:"currentPrice"`
	CurrentBookValuePerShare float64                    `json:"currentBookValuePerShare"`
	IntrinsicValue           float64                    `json:"intrinsicValue"`
	FutureBookValuePerShare  float64                    `json:"futureBookValuePerShare"`
	TerminalValue            float64                    `json:"terminalValue"`
	PresentValueOfResiduals  float64                    `json:"presentValueOfResiduals"`
	PresentValueOfTerminal   float64                    `json:"presentValueOfTerminal"`
	FuturePriceTarget        float64                    `json:"futurePriceTarget"`
	UpsideDownsidePercentage float64                    `json:"upsideDownsidePercentage"`
	PriceTargetCAGR          float64                    `json:"priceTargetCAGR"`
	Projections              []ResidualIncomeProjection `json:"projections"`
}

// ResidualIncomeProjection contains per-year RIM values.
type ResidualIncomeProjection struct {
	Year                   int     `json:"year"`
	BookValuePerShare      float64 `json:"bookValuePerShare"`
	EPS                    float64 `json:"eps"`
	ResidualIncome         float64 `json:"residualIncome"`
	PresentValueOfResidual float64 `json:"presentValueOfResidual"`
}

// ValuationService calculates valuation models across two tiers.
type ValuationService struct{}

// NewValuationService creates a valuation service.
func NewValuationService() *ValuationService {
	return &ValuationService{}
}

// CalculateDCF projects annual free cash flows, discounts them, calculates a
// perpetuity-growth terminal value, and derives the implied share price.
func (service *ValuationService) CalculateDCF(request DCFRequest) (DCFResponse, error) {
	if request.Price < 0 {
		return DCFResponse{}, fmt.Errorf("price must not be negative")
	}
	if request.SharesOutstanding <= 0 {
		return DCFResponse{}, fmt.Errorf("sharesOutstanding must be positive")
	}
	if request.Revenue < 0 {
		return DCFResponse{}, fmt.Errorf("revenue must not be negative")
	}
	if request.YearsToProject <= 0 {
		return DCFResponse{}, fmt.Errorf("yearsToProject must be positive")
	}
	if request.FCFMarginPrediction < 0 {
		return DCFResponse{}, fmt.Errorf("fcfMarginPrediction must not be negative")
	}
	if request.ExpectedRevenueGrowthRate <= -100 {
		return DCFResponse{}, fmt.Errorf("expectedRevenueGrowthRate must be greater than -100")
	}
	if request.ExpectedShareDilution <= -100 {
		return DCFResponse{}, fmt.Errorf("expectedShareDilution must be greater than -100")
	}
	if request.DiscountRate <= -100 {
		return DCFResponse{}, fmt.Errorf("discountRate must be greater than -100")
	}
	if request.TerminalGrowthRate <= -100 {
		return DCFResponse{}, fmt.Errorf("terminalGrowthRate must be greater than -100")
	}
	if request.DiscountRate <= request.TerminalGrowthRate {
		return DCFResponse{}, fmt.Errorf("discountRate must be greater than terminalGrowthRate")
	}

	discountRate := request.DiscountRate / 100
	terminalGrowthRate := request.TerminalGrowthRate / 100
	revenue := request.Revenue
	shares := request.SharesOutstanding
	presentValueOfForecast := 0.0
	futureValueOfForecast := 0.0
	projectedFCF := 0.0
	projections := make([]DCFProjection, 0, request.YearsToProject)
	for year := 0; year < request.YearsToProject; year++ {
		revenue *= 1 + request.ExpectedRevenueGrowthRate/100
		projectedFCF = revenue * request.FCFMarginPrediction / 100
		shares *= 1 + request.ExpectedShareDilution/100
		presentValueOfCashFlow := projectedFCF / math.Pow(1+discountRate, float64(year+1))
		futureValueOfCashFlow := projectedFCF * math.Pow(1+discountRate, float64(request.YearsToProject-year-1))
		presentValueOfForecast += presentValueOfCashFlow
		futureValueOfForecast += futureValueOfCashFlow
		projections = append(projections, DCFProjection{
			Year:                   year + 1,
			Revenue:                revenue,
			FreeCashFlow:           projectedFCF,
			SharesOutstanding:      shares,
			PresentValueOfCashFlow: presentValueOfCashFlow,
			FutureValueOfCashFlow:  futureValueOfCashFlow,
		})
	}

	terminalValue := projectedFCF * (1 + terminalGrowthRate) / (discountRate - terminalGrowthRate)
	presentValueOfTerminal := terminalValue / math.Pow(1+discountRate, float64(request.YearsToProject))
	projectedEquityValue := presentValueOfForecast + presentValueOfTerminal + request.NetCash
	projectedSharePrice := projectedEquityValue / shares
	futureEquityValue := terminalValue + request.NetCash*math.Pow(1+discountRate, float64(request.YearsToProject)) + futureValueOfForecast
	finalFuturePriceTarget := futureEquityValue / shares

	response := DCFResponse{
		CurrentPrice:               request.Price,
		ProjectedRevenue:           revenue,
		ProjectedFCF:               projectedFCF,
		ProjectedSharesOutstanding: shares,
		ProjectedEquityValue:       projectedEquityValue,
		ProjectedSharePrice:        projectedSharePrice,
		FinalFuturePriceTarget:     finalFuturePriceTarget,
		PresentValueOfForecast:     presentValueOfForecast,
		TerminalValue:              terminalValue,
		PresentValueOfTerminal:     presentValueOfTerminal,
		FutureValueOfForecast:      futureValueOfForecast,
		FutureEquityValue:          futureEquityValue,
		Projections:                projections,
	}
	if request.Price > 0 {
		response.UpsideDownsidePercentage = (projectedSharePrice/request.Price - 1) * 100
		if finalFuturePriceTarget > 0 {
			response.PriceTargetCAGR = (math.Pow(finalFuturePriceTarget/request.Price, 1/float64(request.YearsToProject)) - 1) * 100
		}
	}
	return response, nil
}

// CalculateDDM values a stock using the single-stage Gordon Growth DDM.
func (service *ValuationService) CalculateDDM(request DDMRequest) (DDMResponse, error) {
	if request.Price < 0 {
		return DDMResponse{}, fmt.Errorf("price must not be negative")
	}
	if request.DividendPerShare < 0 {
		return DDMResponse{}, fmt.Errorf("dividendPerShare must not be negative")
	}
	if request.DividendGrowthRate <= -100 {
		return DDMResponse{}, fmt.Errorf("dividendGrowthRate must be greater than -100")
	}
	if request.DiscountRate <= -100 {
		return DDMResponse{}, fmt.Errorf("discountRate must be greater than -100")
	}
	if request.DiscountRate <= request.DividendGrowthRate {
		return DDMResponse{}, fmt.Errorf("discountRate must be greater than dividendGrowthRate")
	}

	dividendGrowthRate := request.DividendGrowthRate / 100
	discountRate := request.DiscountRate / 100
	projectedDividend := request.DividendPerShare * (1 + dividendGrowthRate)
	fairValuePerShare := projectedDividend / (discountRate - dividendGrowthRate)

	response := DDMResponse{
		CurrentPrice:      request.Price,
		ProjectedDividend: projectedDividend,
		FairValuePerShare: fairValuePerShare,
	}
	if request.Price > 0 {
		response.UpsideDownsidePercentage = (fairValuePerShare/request.Price - 1) * 100
	}
	return response, nil
}

// CalculateDNI projects net income like DCF but using net margin.
func (service *ValuationService) CalculateDNI(request DNIRequest) (DNIResponse, error) {
	if request.Price < 0 {
		return DNIResponse{}, fmt.Errorf("price must not be negative")
	}
	if request.SharesOutstanding <= 0 {
		return DNIResponse{}, fmt.Errorf("sharesOutstanding must be positive")
	}
	if request.Revenue < 0 {
		return DNIResponse{}, fmt.Errorf("revenue must not be negative")
	}
	if request.YearsToProject <= 0 {
		return DNIResponse{}, fmt.Errorf("yearsToProject must be positive")
	}
	if request.ExpectedNetMargin < 0 {
		return DNIResponse{}, fmt.Errorf("expectedNetMargin must not be negative")
	}
	if request.ExpectedRevenueGrowthRate <= -100 {
		return DNIResponse{}, fmt.Errorf("expectedRevenueGrowthRate must be greater than -100")
	}
	if request.ExpectedShareDilution <= -100 {
		return DNIResponse{}, fmt.Errorf("expectedShareDilution must be greater than -100")
	}
	if request.DiscountRate <= -100 {
		return DNIResponse{}, fmt.Errorf("discountRate must be greater than -100")
	}
	if request.TerminalGrowthRate <= -100 {
		return DNIResponse{}, fmt.Errorf("terminalGrowthRate must be greater than -100")
	}
	if request.DiscountRate <= request.TerminalGrowthRate {
		return DNIResponse{}, fmt.Errorf("discountRate must be greater than terminalGrowthRate")
	}

	discountRate := request.DiscountRate / 100
	terminalGrowthRate := request.TerminalGrowthRate / 100
	revenue := request.Revenue
	shares := request.SharesOutstanding
	presentValueOfForecast := 0.0
	futureValueOfForecast := 0.0
	projectedNetIncome := 0.0
	projections := make([]DNIProjection, 0, request.YearsToProject)
	for year := 0; year < request.YearsToProject; year++ {
		revenue *= 1 + request.ExpectedRevenueGrowthRate/100
		projectedNetIncome = revenue * request.ExpectedNetMargin / 100
		shares *= 1 + request.ExpectedShareDilution/100
		presentValueOfCashFlow := projectedNetIncome / math.Pow(1+discountRate, float64(year+1))
		futureValueOfCashFlow := projectedNetIncome * math.Pow(1+discountRate, float64(request.YearsToProject-year-1))
		presentValueOfForecast += presentValueOfCashFlow
		futureValueOfForecast += futureValueOfCashFlow
		projections = append(projections, DNIProjection{
			Year:                   year + 1,
			Revenue:                revenue,
			NetIncome:              projectedNetIncome,
			SharesOutstanding:      shares,
			PresentValueOfCashFlow: presentValueOfCashFlow,
			FutureValueOfCashFlow:  futureValueOfCashFlow,
		})
	}

	terminalValue := projectedNetIncome * (1 + terminalGrowthRate) / (discountRate - terminalGrowthRate)
	presentValueOfTerminal := terminalValue / math.Pow(1+discountRate, float64(request.YearsToProject))
	projectedEquityValue := presentValueOfForecast + presentValueOfTerminal + request.NetCash
	projectedSharePrice := projectedEquityValue / shares
	futureEquityValue := terminalValue + request.NetCash*math.Pow(1+discountRate, float64(request.YearsToProject)) + futureValueOfForecast
	finalFuturePriceTarget := futureEquityValue / shares

	response := DNIResponse{
		CurrentPrice:               request.Price,
		ProjectedRevenue:           revenue,
		ProjectedNetIncome:         projectedNetIncome,
		ProjectedSharesOutstanding: shares,
		ProjectedEquityValue:       projectedEquityValue,
		ProjectedSharePrice:        projectedSharePrice,
		FinalFuturePriceTarget:     finalFuturePriceTarget,
		PresentValueOfForecast:     presentValueOfForecast,
		TerminalValue:              terminalValue,
		PresentValueOfTerminal:     presentValueOfTerminal,
		FutureValueOfForecast:      futureValueOfForecast,
		FutureEquityValue:          futureEquityValue,
		Projections:                projections,
	}
	if request.Price > 0 {
		response.UpsideDownsidePercentage = (projectedSharePrice/request.Price - 1) * 100
		if finalFuturePriceTarget > 0 {
			response.PriceTargetCAGR = (math.Pow(finalFuturePriceTarget/request.Price, 1/float64(request.YearsToProject)) - 1) * 100
		}
	}
	return response, nil
}

// CalculateMeanPs values a stock using an undiscounted exit-multiple on sales.
func (service *ValuationService) CalculateMeanPs(request MeanPsRequest) (MeanPsResponse, error) {
	if request.Price < 0 {
		return MeanPsResponse{}, fmt.Errorf("price must not be negative")
	}
	if request.SharesOutstanding <= 0 {
		return MeanPsResponse{}, fmt.Errorf("sharesOutstanding must be positive")
	}
	if request.Revenue < 0 {
		return MeanPsResponse{}, fmt.Errorf("revenue must not be negative")
	}
	if request.ExpectedRevenueGrowthRate <= -100 {
		return MeanPsResponse{}, fmt.Errorf("expectedRevenueGrowthRate must be greater than -100")
	}
	if request.YearsToProject <= 0 {
		return MeanPsResponse{}, fmt.Errorf("yearsToProject must be positive")
	}
	if request.ExpectedShareDilution <= -100 {
		return MeanPsResponse{}, fmt.Errorf("expectedShareDilution must be greater than -100")
	}
	if request.ExpectedPsMultiple <= 0 {
		return MeanPsResponse{}, fmt.Errorf("expectedPsMultiple must be positive")
	}

	futureRevenue := request.Revenue * math.Pow(1+request.ExpectedRevenueGrowthRate/100, float64(request.YearsToProject))
	futureSharesOutstanding := request.SharesOutstanding * math.Pow(1+request.ExpectedShareDilution/100, float64(request.YearsToProject))
	futureEquityValue := futureRevenue * request.ExpectedPsMultiple
	futurePriceTarget := futureEquityValue / futureSharesOutstanding

	response := MeanPsResponse{
		CurrentPrice:            request.Price,
		FutureRevenue:           futureRevenue,
		FutureSharesOutstanding: futureSharesOutstanding,
		FutureEquityValue:       futureEquityValue,
		FuturePriceTarget:       futurePriceTarget,
	}
	if request.Price > 0 {
		response.UpsideDownsidePercentage = (futurePriceTarget/request.Price - 1) * 100
		if futurePriceTarget > 0 {
			response.PriceTargetCAGR = (math.Pow(futurePriceTarget/request.Price, 1/float64(request.YearsToProject)) - 1) * 100
		}
	}
	return response, nil
}

// CalculateMeanPe values a stock using an undiscounted exit-multiple on earnings.
func (service *ValuationService) CalculateMeanPe(request MeanPeRequest) (MeanPeResponse, error) {
	if request.Price < 0 {
		return MeanPeResponse{}, fmt.Errorf("price must not be negative")
	}
	if request.YearsToProject <= 0 {
		return MeanPeResponse{}, fmt.Errorf("yearsToProject must be positive")
	}
	if request.ExpectedEpsGrowthRate <= -100 {
		return MeanPeResponse{}, fmt.Errorf("expectedEpsGrowthRate must be greater than -100")
	}
	if request.ExpectedPeMultiple <= 0 {
		return MeanPeResponse{}, fmt.Errorf("expectedPeMultiple must be positive")
	}

	futureEPS := request.EPS * math.Pow(1+request.ExpectedEpsGrowthRate/100, float64(request.YearsToProject))
	futurePriceTarget := futureEPS * request.ExpectedPeMultiple

	response := MeanPeResponse{
		CurrentPrice:      request.Price,
		CurrentEPS:        request.EPS,
		FutureEPS:         futureEPS,
		FuturePriceTarget: futurePriceTarget,
	}
	if request.Price > 0 {
		response.UpsideDownsidePercentage = (futurePriceTarget/request.Price - 1) * 100
		if futurePriceTarget > 0 {
			response.PriceTargetCAGR = (math.Pow(futurePriceTarget/request.Price, 1/float64(request.YearsToProject)) - 1) * 100
		}
	}
	return response, nil
}

// CalculateGraham computes the Graham Number: sqrt(22.5 * EPS * BookValuePerShare).
func (service *ValuationService) CalculateGraham(request GrahamRequest) (GrahamResponse, error) {
	if request.Price < 0 {
		return GrahamResponse{}, fmt.Errorf("price must not be negative")
	}
	if request.EPS <= 0 {
		return GrahamResponse{}, fmt.Errorf("eps must be positive")
	}
	if request.BookValuePerShare <= 0 {
		return GrahamResponse{}, fmt.Errorf("bookValuePerShare must be positive")
	}

	grahamNumber := math.Sqrt(22.5 * request.EPS * request.BookValuePerShare)

	response := GrahamResponse{
		CurrentPrice:      request.Price,
		EPS:               request.EPS,
		BookValuePerShare: request.BookValuePerShare,
		GrahamNumber:      grahamNumber,
	}
	if request.Price > 0 {
		response.UpsideDownsidePercentage = (grahamNumber/request.Price - 1) * 100
	}
	return response, nil
}

// CalculateMeanPb values a stock using an undiscounted exit-multiple on book value.
func (service *ValuationService) CalculateMeanPb(request MeanPbRequest) (MeanPbResponse, error) {
	if request.Price < 0 {
		return MeanPbResponse{}, fmt.Errorf("price must not be negative")
	}
	if request.BookValuePerShare <= 0 {
		return MeanPbResponse{}, fmt.Errorf("bookValuePerShare must be positive")
	}
	if request.ExpectedBookGrowthRate <= -100 {
		return MeanPbResponse{}, fmt.Errorf("expectedBookGrowthRate must be greater than -100")
	}
	if request.YearsToProject <= 0 {
		return MeanPbResponse{}, fmt.Errorf("yearsToProject must be positive")
	}
	if request.ExpectedPbMultiple <= 0 {
		return MeanPbResponse{}, fmt.Errorf("expectedPbMultiple must be positive")
	}

	futureBookValuePerShare := request.BookValuePerShare * math.Pow(1+request.ExpectedBookGrowthRate/100, float64(request.YearsToProject))
	futurePriceTarget := futureBookValuePerShare * request.ExpectedPbMultiple

	response := MeanPbResponse{
		CurrentPrice:             request.Price,
		CurrentBookValuePerShare: request.BookValuePerShare,
		FutureBookValuePerShare:  futureBookValuePerShare,
		FuturePriceTarget:        futurePriceTarget,
	}
	if request.Price > 0 {
		response.UpsideDownsidePercentage = (futurePriceTarget/request.Price - 1) * 100
		if futurePriceTarget > 0 {
			response.PriceTargetCAGR = (math.Pow(futurePriceTarget/request.Price, 1/float64(request.YearsToProject)) - 1) * 100
		}
	}
	return response, nil
}

// CalculateResidualIncome values a stock using the Residual Income Model.
func (service *ValuationService) CalculateResidualIncome(request ResidualIncomeRequest) (ResidualIncomeResponse, error) {
	if request.Price < 0 {
		return ResidualIncomeResponse{}, fmt.Errorf("price must not be negative")
	}
	if request.BookValuePerShare <= 0 {
		return ResidualIncomeResponse{}, fmt.Errorf("bookValuePerShare must be positive")
	}
	if request.ReturnOnEquity <= -100 {
		return ResidualIncomeResponse{}, fmt.Errorf("returnOnEquity must be greater than -100")
	}
	if request.DividendPayoutRatio < 0 || request.DividendPayoutRatio > 100 {
		return ResidualIncomeResponse{}, fmt.Errorf("dividendPayoutRatio must be between 0 and 100")
	}
	if request.CostOfEquity <= -100 {
		return ResidualIncomeResponse{}, fmt.Errorf("costOfEquity must be greater than -100")
	}
	if request.TerminalGrowthRate <= -100 {
		return ResidualIncomeResponse{}, fmt.Errorf("terminalGrowthRate must be greater than -100")
	}
	if request.YearsToProject <= 0 {
		return ResidualIncomeResponse{}, fmt.Errorf("yearsToProject must be positive")
	}
	if request.CostOfEquity <= request.TerminalGrowthRate {
		return ResidualIncomeResponse{}, fmt.Errorf("costOfEquity must be greater than terminalGrowthRate")
	}

	ke := request.CostOfEquity / 100
	roe := request.ReturnOnEquity / 100
	payout := request.DividendPayoutRatio / 100
	g := request.TerminalGrowthRate / 100

	bvps := request.BookValuePerShare
	presentValueOfResiduals := 0.0
	var lastResidual float64
	projections := make([]ResidualIncomeProjection, 0, request.YearsToProject)
	for year := 1; year <= request.YearsToProject; year++ {
		eps := bvps * roe
		residual := (roe - ke) * bvps
		pvResidual := residual / math.Pow(1+ke, float64(year))
		presentValueOfResiduals += pvResidual
		projections = append(projections, ResidualIncomeProjection{
			Year:                   year,
			BookValuePerShare:      bvps,
			EPS:                    eps,
			ResidualIncome:         residual,
			PresentValueOfResidual: pvResidual,
		})
		lastResidual = residual
		// Retained earnings increase book value.
		bvps = bvps + eps*(1-payout)
	}

	terminalValue := lastResidual * (1 + g) / (ke - g)
	presentValueOfTerminal := terminalValue / math.Pow(1+ke, float64(request.YearsToProject))
	intrinsicValue := request.BookValuePerShare + presentValueOfResiduals + presentValueOfTerminal
	futurePriceTarget := bvps + terminalValue

	response := ResidualIncomeResponse{
		CurrentPrice:             request.Price,
		CurrentBookValuePerShare: request.BookValuePerShare,
		IntrinsicValue:           intrinsicValue,
		FutureBookValuePerShare:  bvps,
		TerminalValue:            terminalValue,
		PresentValueOfResiduals:  presentValueOfResiduals,
		PresentValueOfTerminal:   presentValueOfTerminal,
		FuturePriceTarget:        futurePriceTarget,
		Projections:              projections,
	}
	if request.Price > 0 {
		response.UpsideDownsidePercentage = (intrinsicValue/request.Price - 1) * 100
		if futurePriceTarget > 0 {
			response.PriceTargetCAGR = (math.Pow(futurePriceTarget/request.Price, 1/float64(request.YearsToProject)) - 1) * 100
		}
	}
	return response, nil
}

// --- Tier 1 scenario batch wrappers (bear/base/bull) ---

type DCFScenariosRequest struct {
	Bear DCFRequest `json:"bear"`
	Base DCFRequest `json:"base"`
	Bull DCFRequest `json:"bull"`
}

type DCFScenariosResponse struct {
	Bear   *DCFResponse      `json:"bear,omitempty"`
	Base   *DCFResponse      `json:"base,omitempty"`
	Bull   *DCFResponse      `json:"bull,omitempty"`
	Errors map[string]string `json:"errors,omitempty"`
}

func (service *ValuationService) CalculateDCFScenarios(request DCFScenariosRequest) DCFScenariosResponse {
	response := DCFScenariosResponse{Errors: make(map[string]string)}
	if result, err := service.CalculateDCF(request.Bear); err != nil {
		response.Errors["bear"] = err.Error()
	} else {
		response.Bear = &result
	}
	if result, err := service.CalculateDCF(request.Base); err != nil {
		response.Errors["base"] = err.Error()
	} else {
		response.Base = &result
	}
	if result, err := service.CalculateDCF(request.Bull); err != nil {
		response.Errors["bull"] = err.Error()
	} else {
		response.Bull = &result
	}
	if len(response.Errors) == 0 {
		response.Errors = nil
	}
	return response
}

type DNIScenariosRequest struct {
	Bear DNIRequest `json:"bear"`
	Base DNIRequest `json:"base"`
	Bull DNIRequest `json:"bull"`
}

type DNIScenariosResponse struct {
	Bear   *DNIResponse      `json:"bear,omitempty"`
	Base   *DNIResponse      `json:"base,omitempty"`
	Bull   *DNIResponse      `json:"bull,omitempty"`
	Errors map[string]string `json:"errors,omitempty"`
}

func (service *ValuationService) CalculateDNIScenarios(request DNIScenariosRequest) DNIScenariosResponse {
	response := DNIScenariosResponse{Errors: make(map[string]string)}
	if result, err := service.CalculateDNI(request.Bear); err != nil {
		response.Errors["bear"] = err.Error()
	} else {
		response.Bear = &result
	}
	if result, err := service.CalculateDNI(request.Base); err != nil {
		response.Errors["base"] = err.Error()
	} else {
		response.Base = &result
	}
	if result, err := service.CalculateDNI(request.Bull); err != nil {
		response.Errors["bull"] = err.Error()
	} else {
		response.Bull = &result
	}
	if len(response.Errors) == 0 {
		response.Errors = nil
	}
	return response
}

type ResidualIncomeScenariosRequest struct {
	Bear ResidualIncomeRequest `json:"bear"`
	Base ResidualIncomeRequest `json:"base"`
	Bull ResidualIncomeRequest `json:"bull"`
}

type ResidualIncomeScenariosResponse struct {
	Bear   *ResidualIncomeResponse `json:"bear,omitempty"`
	Base   *ResidualIncomeResponse `json:"base,omitempty"`
	Bull   *ResidualIncomeResponse `json:"bull,omitempty"`
	Errors map[string]string       `json:"errors,omitempty"`
}

func (service *ValuationService) CalculateResidualIncomeScenarios(request ResidualIncomeScenariosRequest) ResidualIncomeScenariosResponse {
	response := ResidualIncomeScenariosResponse{Errors: make(map[string]string)}
	if result, err := service.CalculateResidualIncome(request.Bear); err != nil {
		response.Errors["bear"] = err.Error()
	} else {
		response.Bear = &result
	}
	if result, err := service.CalculateResidualIncome(request.Base); err != nil {
		response.Errors["base"] = err.Error()
	} else {
		response.Base = &result
	}
	if result, err := service.CalculateResidualIncome(request.Bull); err != nil {
		response.Errors["bull"] = err.Error()
	} else {
		response.Bull = &result
	}
	if len(response.Errors) == 0 {
		response.Errors = nil
	}
	return response
}

type MeanPsScenariosRequest struct {
	Bear MeanPsRequest `json:"bear"`
	Base MeanPsRequest `json:"base"`
	Bull MeanPsRequest `json:"bull"`
}

type MeanPsScenariosResponse struct {
	Bear   *MeanPsResponse   `json:"bear,omitempty"`
	Base   *MeanPsResponse   `json:"base,omitempty"`
	Bull   *MeanPsResponse   `json:"bull,omitempty"`
	Errors map[string]string `json:"errors,omitempty"`
}

func (service *ValuationService) CalculateMeanPsScenarios(request MeanPsScenariosRequest) MeanPsScenariosResponse {
	response := MeanPsScenariosResponse{Errors: make(map[string]string)}
	if result, err := service.CalculateMeanPs(request.Bear); err != nil {
		response.Errors["bear"] = err.Error()
	} else {
		response.Bear = &result
	}
	if result, err := service.CalculateMeanPs(request.Base); err != nil {
		response.Errors["base"] = err.Error()
	} else {
		response.Base = &result
	}
	if result, err := service.CalculateMeanPs(request.Bull); err != nil {
		response.Errors["bull"] = err.Error()
	} else {
		response.Bull = &result
	}
	if len(response.Errors) == 0 {
		response.Errors = nil
	}
	return response
}

type MeanPeScenariosRequest struct {
	Bear MeanPeRequest `json:"bear"`
	Base MeanPeRequest `json:"base"`
	Bull MeanPeRequest `json:"bull"`
}

type MeanPeScenariosResponse struct {
	Bear   *MeanPeResponse   `json:"bear,omitempty"`
	Base   *MeanPeResponse   `json:"base,omitempty"`
	Bull   *MeanPeResponse   `json:"bull,omitempty"`
	Errors map[string]string `json:"errors,omitempty"`
}

func (service *ValuationService) CalculateMeanPeScenarios(request MeanPeScenariosRequest) MeanPeScenariosResponse {
	response := MeanPeScenariosResponse{Errors: make(map[string]string)}
	if result, err := service.CalculateMeanPe(request.Bear); err != nil {
		response.Errors["bear"] = err.Error()
	} else {
		response.Bear = &result
	}
	if result, err := service.CalculateMeanPe(request.Base); err != nil {
		response.Errors["base"] = err.Error()
	} else {
		response.Base = &result
	}
	if result, err := service.CalculateMeanPe(request.Bull); err != nil {
		response.Errors["bull"] = err.Error()
	} else {
		response.Bull = &result
	}
	if len(response.Errors) == 0 {
		response.Errors = nil
	}
	return response
}

type MeanPbScenariosRequest struct {
	Bear MeanPbRequest `json:"bear"`
	Base MeanPbRequest `json:"base"`
	Bull MeanPbRequest `json:"bull"`
}

type MeanPbScenariosResponse struct {
	Bear   *MeanPbResponse   `json:"bear,omitempty"`
	Base   *MeanPbResponse   `json:"base,omitempty"`
	Bull   *MeanPbResponse   `json:"bull,omitempty"`
	Errors map[string]string `json:"errors,omitempty"`
}

func (service *ValuationService) CalculateMeanPbScenarios(request MeanPbScenariosRequest) MeanPbScenariosResponse {
	response := MeanPbScenariosResponse{Errors: make(map[string]string)}
	if result, err := service.CalculateMeanPb(request.Bear); err != nil {
		response.Errors["bear"] = err.Error()
	} else {
		response.Bear = &result
	}
	if result, err := service.CalculateMeanPb(request.Base); err != nil {
		response.Errors["base"] = err.Error()
	} else {
		response.Base = &result
	}
	if result, err := service.CalculateMeanPb(request.Bull); err != nil {
		response.Errors["bull"] = err.Error()
	} else {
		response.Bull = &result
	}
	if len(response.Errors) == 0 {
		response.Errors = nil
	}
	return response
}

type DDMScenariosRequest struct {
	Bear DDMRequest `json:"bear"`
	Base DDMRequest `json:"base"`
	Bull DDMRequest `json:"bull"`
}

type DDMScenariosResponse struct {
	Bear   *DDMResponse      `json:"bear,omitempty"`
	Base   *DDMResponse      `json:"base,omitempty"`
	Bull   *DDMResponse      `json:"bull,omitempty"`
	Errors map[string]string `json:"errors,omitempty"`
}

func (service *ValuationService) CalculateDDMScenarios(request DDMScenariosRequest) DDMScenariosResponse {
	response := DDMScenariosResponse{Errors: make(map[string]string)}
	if result, err := service.CalculateDDM(request.Bear); err != nil {
		response.Errors["bear"] = err.Error()
	} else {
		response.Bear = &result
	}
	if result, err := service.CalculateDDM(request.Base); err != nil {
		response.Errors["base"] = err.Error()
	} else {
		response.Base = &result
	}
	if result, err := service.CalculateDDM(request.Bull); err != nil {
		response.Errors["bull"] = err.Error()
	} else {
		response.Bull = &result
	}
	if len(response.Errors) == 0 {
		response.Errors = nil
	}
	return response
}
