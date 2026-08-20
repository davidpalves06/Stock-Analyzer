package service

import (
	"math"
	"testing"
)

func TestCalculateDCFUsesDilutedSharesForPresentValue(t *testing.T) {
	service := NewValuationService()
	response, err := service.CalculateDCF(DCFRequest{
		Price:                        100,
		SharesOutstanding:            100,
		Revenue:                      1000,
		ExpectedShareDilution:        10,
		YearsToProject:               2,
		FCFMarginPrediction:          10,
		ExpectedRevenueGrowthPerYear: []float64{0, 0},
		DiscountRate:                 10,
		TerminalGrowthRate:           0,
	})
	if err != nil {
		t.Fatalf("CalculateDCF returned an error: %v", err)
	}

	// PV of the terminal value and forecast cash flows is 1,000. Both price
	// outputs must use the diluted 121 shares.
	if !almostEqual(response.ProjectedSharePrice, 1000.0/121.0) {
		t.Fatalf("ProjectedSharePrice = %v, want %v", response.ProjectedSharePrice, 1000.0/121.0)
	}
	if !almostEqual(response.FutureValueOfForecast, 210) {
		t.Fatalf("FutureValueOfForecast = %v, want 210", response.FutureValueOfForecast)
	}
	if !almostEqual(response.FutureEquityValue, 1210) {
		t.Fatalf("FutureEquityValue = %v, want 1210", response.FutureEquityValue)
	}
	if !almostEqual(response.FinalFuturePriceTarget, 10) {
		t.Fatalf("FinalFuturePriceTarget = %v, want 10", response.FinalFuturePriceTarget)
	}
}

func TestCalculateDCFCompoundsNetCashIntoFutureEquityValue(t *testing.T) {
	service := NewValuationService()
	response, err := service.CalculateDCF(DCFRequest{
		Price:                        100,
		SharesOutstanding:            100,
		Revenue:                      1000,
		NetCash:                      100,
		ExpectedShareDilution:        10,
		YearsToProject:               2,
		FCFMarginPrediction:          10,
		ExpectedRevenueGrowthPerYear: []float64{0, 0},
		DiscountRate:                 10,
		TerminalGrowthRate:           0,
	})
	if err != nil {
		t.Fatalf("CalculateDCF returned an error: %v", err)
	}

	// Net cash stays at present value in the equity value...
	if !almostEqual(response.ProjectedEquityValue, 1100) {
		t.Fatalf("ProjectedEquityValue = %v, want 1100", response.ProjectedEquityValue)
	}
	// ...but is compounded to year-N dollars (100 * 1.1^2 = 121) for the
	// future equity value: 1000 + 121 + 210 = 1331.
	if !almostEqual(response.FutureEquityValue, 1331) {
		t.Fatalf("FutureEquityValue = %v, want 1331", response.FutureEquityValue)
	}
	if !almostEqual(response.FinalFuturePriceTarget, 11) {
		t.Fatalf("FinalFuturePriceTarget = %v, want 11", response.FinalFuturePriceTarget)
	}
}

func almostEqual(left, right float64) bool {
	return math.Abs(left-right) < 0.000001
}
