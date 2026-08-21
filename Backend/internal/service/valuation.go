package service

import (
	"fmt"
	"math"
)

// DCFRequest contains the assumptions used to project a company's future
// terminal-year share price.
type DCFRequest struct {
	Price                        float64   `json:"price"`
	SharesOutstanding            float64   `json:"sharesOutstanding"`
	Revenue                      float64   `json:"revenue"`
	NetCash                      float64   `json:"netCash"`
	ExpectedShareDilution        float64   `json:"expectedShareDilution"`
	YearsToProject               int       `json:"yearsToProject"`
	FCFMarginPrediction          float64   `json:"fcfMarginPrediction"`
	ExpectedRevenueGrowthPerYear []float64 `json:"expectedRevenueGrowthPerYear"`
	DiscountRate                 float64   `json:"discountRate"`
	TerminalGrowthRate           float64   `json:"terminalGrowthRate"`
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

// ValuationService calculates valuation models.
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
	if len(request.ExpectedRevenueGrowthPerYear) != request.YearsToProject {
		return DCFResponse{}, fmt.Errorf("expectedRevenueGrowthPerYear must contain one entry for each projected year")
	}
	if request.FCFMarginPrediction < 0 {
		return DCFResponse{}, fmt.Errorf("fcfMarginPrediction must not be negative")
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
	for year, growth := range request.ExpectedRevenueGrowthPerYear {
		if growth <= -100 {
			return DCFResponse{}, fmt.Errorf("expectedRevenueGrowthPerYear[%d] must be greater than -100", year)
		}
		revenue *= 1 + growth/100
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
