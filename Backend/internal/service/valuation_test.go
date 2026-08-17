package service

import (
	"math"
	"testing"
)

func TestCalculateDCFUsesStartingSharesForPresentValue(t *testing.T) {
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

	// PV of the terminal value and forecast cash flows is 1,000. The present
	// price must use the initial 100 shares, not the diluted 121 shares.
	if !almostEqual(response.ProjectedSharePrice, 10) {
		t.Fatalf("ProjectedSharePrice = %v, want 10", response.ProjectedSharePrice)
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

func almostEqual(left, right float64) bool {
	return math.Abs(left-right) < 0.000001
}
