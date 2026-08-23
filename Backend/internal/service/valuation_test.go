package service

import (
	"math"
	"testing"
)

func TestCalculateDCFUsesDilutedSharesForPresentValue(t *testing.T) {
	service := NewValuationService()
	response, err := service.CalculateDCF(DCFRequest{
		Price:                     100,
		SharesOutstanding:         100,
		Revenue:                   1000,
		ExpectedShareDilution:     10,
		YearsToProject:            2,
		FCFMarginPrediction:       10,
		ExpectedRevenueGrowthRate: 0,
		DiscountRate:              10,
		TerminalGrowthRate:        0,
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
		Price:                     100,
		SharesOutstanding:         100,
		Revenue:                   1000,
		NetCash:                   100,
		ExpectedShareDilution:     10,
		YearsToProject:            2,
		FCFMarginPrediction:       10,
		ExpectedRevenueGrowthRate: 0,
		DiscountRate:              10,
		TerminalGrowthRate:        0,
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

func TestCalculateDCFCompoundsRevenueAtConstantGrowthRate(t *testing.T) {
	service := NewValuationService()
	response, err := service.CalculateDCF(DCFRequest{
		SharesOutstanding:         100,
		Revenue:                   1000,
		YearsToProject:            2,
		FCFMarginPrediction:       10,
		ExpectedRevenueGrowthRate: 10,
		DiscountRate:              10,
		TerminalGrowthRate:        0,
	})
	if err != nil {
		t.Fatalf("CalculateDCF returned an error: %v", err)
	}

	// Revenue compounds at a constant 10% per year: 1000 -> 1100 -> 1210.
	if !almostEqual(response.ProjectedRevenue, 1210) {
		t.Fatalf("ProjectedRevenue = %v, want 1210", response.ProjectedRevenue)
	}
	wantProjections := []DCFProjection{
		{Year: 1, Revenue: 1100, FreeCashFlow: 110, SharesOutstanding: 100, PresentValueOfCashFlow: 100, FutureValueOfCashFlow: 121},
		{Year: 2, Revenue: 1210, FreeCashFlow: 121, SharesOutstanding: 100, PresentValueOfCashFlow: 100, FutureValueOfCashFlow: 121},
	}
	if len(response.Projections) != len(wantProjections) {
		t.Fatalf("got %d projections, want %d", len(response.Projections), len(wantProjections))
	}
	for index, projection := range response.Projections {
		want := wantProjections[index]
		if projection.Year != want.Year ||
			!almostEqual(projection.Revenue, want.Revenue) ||
			!almostEqual(projection.FreeCashFlow, want.FreeCashFlow) ||
			!almostEqual(projection.SharesOutstanding, want.SharesOutstanding) ||
			!almostEqual(projection.PresentValueOfCashFlow, want.PresentValueOfCashFlow) ||
			!almostEqual(projection.FutureValueOfCashFlow, want.FutureValueOfCashFlow) {
			t.Fatalf("projection[%d] = %+v, want %+v", index, projection, want)
		}
	}

	// TV = 121 / 0.10 = 1210; PV(TV) = 1000; PV forecast = 200.
	if !almostEqual(response.TerminalValue, 1210) {
		t.Fatalf("TerminalValue = %v, want 1210", response.TerminalValue)
	}
	if !almostEqual(response.ProjectedEquityValue, 1200) {
		t.Fatalf("ProjectedEquityValue = %v, want 1200", response.ProjectedEquityValue)
	}
	if !almostEqual(response.ProjectedSharePrice, 12) {
		t.Fatalf("ProjectedSharePrice = %v, want 12", response.ProjectedSharePrice)
	}
	// Future equity value = 1210 + 242 = 1452 over 100 shares.
	if !almostEqual(response.FutureValueOfForecast, 242) {
		t.Fatalf("FutureValueOfForecast = %v, want 242", response.FutureValueOfForecast)
	}
	if !almostEqual(response.FinalFuturePriceTarget, 14.52) {
		t.Fatalf("FinalFuturePriceTarget = %v, want 14.52", response.FinalFuturePriceTarget)
	}
}

func TestCalculateDCFRejectsInvalidGrowthRate(t *testing.T) {
	service := NewValuationService()
	_, err := service.CalculateDCF(DCFRequest{
		SharesOutstanding:         100,
		YearsToProject:            2,
		ExpectedRevenueGrowthRate: -100,
	})
	if err == nil {
		t.Fatal("expected expectedRevenueGrowthRate validation error")
	}
}

func almostEqual(left, right float64) bool {
	return math.Abs(left-right) < 0.000001
}
