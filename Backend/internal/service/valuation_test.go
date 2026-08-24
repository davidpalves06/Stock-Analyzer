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

func TestCalculateDDM(t *testing.T) {
	service := NewValuationService()
	response, err := service.CalculateDDM(DDMRequest{
		Price:              10,
		DividendPerShare:   1,
		DividendGrowthRate: 5,
		DiscountRate:       10,
	})
	if err != nil {
		t.Fatalf("CalculateDDM returned error: %v", err)
	}
	// D1 = 1.05, fair = 1.05 / 0.05 = 21.
	if !almostEqual(response.ProjectedDividend, 1.05) {
		t.Fatalf("ProjectedDividend = %v, want 1.05", response.ProjectedDividend)
	}
	if !almostEqual(response.FairValuePerShare, 21) {
		t.Fatalf("FairValuePerShare = %v, want 21", response.FairValuePerShare)
	}
	if !almostEqual(response.UpsideDownsidePercentage, 110) {
		t.Fatalf("UpsideDownsidePercentage = %v, want 110", response.UpsideDownsidePercentage)
	}
}

func TestCalculateDDMRejectsInvalidInputs(t *testing.T) {
	service := NewValuationService()
	if _, err := service.CalculateDDM(DDMRequest{DividendPerShare: 1, DividendGrowthRate: 5, DiscountRate: 5}); err == nil {
		t.Fatal("expected discount <= growth error")
	}
	if _, err := service.CalculateDDM(DDMRequest{DividendPerShare: -1, DiscountRate: 10}); err == nil {
		t.Fatal("expected negative dividend error")
	}
	if _, err := service.CalculateDDM(DDMRequest{DividendGrowthRate: -100, DiscountRate: 10}); err == nil {
		t.Fatal("expected growth validation error")
	}
}

func TestCalculateDNI(t *testing.T) {
	service := NewValuationService()
	response, err := service.CalculateDNI(DNIRequest{
		Price:                     100,
		SharesOutstanding:         100,
		Revenue:                   1000,
		YearsToProject:            2,
		ExpectedNetMargin:         10,
		ExpectedRevenueGrowthRate: 10,
		DiscountRate:              10,
		TerminalGrowthRate:        0,
	})
	if err != nil {
		t.Fatalf("CalculateDNI returned error: %v", err)
	}
	// Same math as DCF test: revenue 1210, NI 121, TV 1210, equity 1200.
	if !almostEqual(response.ProjectedRevenue, 1210) {
		t.Fatalf("ProjectedRevenue = %v, want 1210", response.ProjectedRevenue)
	}
	if !almostEqual(response.ProjectedNetIncome, 121) {
		t.Fatalf("ProjectedNetIncome = %v, want 121", response.ProjectedNetIncome)
	}
	if !almostEqual(response.TerminalValue, 1210) {
		t.Fatalf("TerminalValue = %v, want 1210", response.TerminalValue)
	}
	if !almostEqual(response.ProjectedSharePrice, 12) {
		t.Fatalf("ProjectedSharePrice = %v, want 12", response.ProjectedSharePrice)
	}
	if len(response.Projections) != 2 {
		t.Fatalf("got %d projections, want 2", len(response.Projections))
	}
	if response.Projections[0].NetIncome != 110 || response.Projections[1].NetIncome != 121 {
		t.Fatalf("unexpected NI projections: %+v", response.Projections)
	}
}

func TestCalculateMeanPs(t *testing.T) {
	service := NewValuationService()
	response, err := service.CalculateMeanPs(MeanPsRequest{
		Price:                     20,
		SharesOutstanding:         100,
		Revenue:                   1000,
		ExpectedRevenueGrowthRate: 10,
		YearsToProject:            2,
		ExpectedShareDilution:     0,
		ExpectedPsMultiple:        2,
	})
	if err != nil {
		t.Fatalf("CalculateMeanPs returned error: %v", err)
	}
	// futureRevenue = 1210, equity = 2420, price = 24.2
	if !almostEqual(response.FutureRevenue, 1210) {
		t.Fatalf("FutureRevenue = %v, want 1210", response.FutureRevenue)
	}
	if !almostEqual(response.FutureEquityValue, 2420) {
		t.Fatalf("FutureEquityValue = %v, want 2420", response.FutureEquityValue)
	}
	if !almostEqual(response.FuturePriceTarget, 24.2) {
		t.Fatalf("FuturePriceTarget = %v, want 24.2", response.FuturePriceTarget)
	}
	if !almostEqual(response.UpsideDownsidePercentage, 21) {
		t.Fatalf("Upside = %v, want 21", response.UpsideDownsidePercentage)
	}
	wantCAGR := (math.Pow(24.2/20, 0.5) - 1) * 100
	if !almostEqual(response.PriceTargetCAGR, wantCAGR) {
		t.Fatalf("CAGR = %v, want %v", response.PriceTargetCAGR, wantCAGR)
	}
}

func TestCalculateMeanPsRejectsInvalidMultiple(t *testing.T) {
	service := NewValuationService()
	if _, err := service.CalculateMeanPs(MeanPsRequest{SharesOutstanding: 100, Revenue: 1000, YearsToProject: 2, ExpectedPsMultiple: 0}); err == nil {
		t.Fatal("expected multiple validation error")
	}
}

func TestCalculateMeanPe(t *testing.T) {
	service := NewValuationService()
	response, err := service.CalculateMeanPe(MeanPeRequest{
		Price:                 20,
		EPS:                   2,
		ExpectedEpsGrowthRate: 10,
		YearsToProject:        2,
		ExpectedPeMultiple:    15,
	})
	if err != nil {
		t.Fatalf("CalculateMeanPe returned error: %v", err)
	}
	// futureEPS = 2 * 1.21 = 2.42, price = 36.3
	if !almostEqual(response.FutureEPS, 2.42) {
		t.Fatalf("FutureEPS = %v, want 2.42", response.FutureEPS)
	}
	if !almostEqual(response.FuturePriceTarget, 36.3) {
		t.Fatalf("FuturePriceTarget = %v, want 36.3", response.FuturePriceTarget)
	}
	wantCAGR := (math.Pow(36.3/20, 0.5) - 1) * 100
	if !almostEqual(response.PriceTargetCAGR, wantCAGR) {
		t.Fatalf("CAGR = %v, want %v", response.PriceTargetCAGR, wantCAGR)
	}
}

func TestCalculateMeanPeRejectsInvalidMultiple(t *testing.T) {
	service := NewValuationService()
	if _, err := service.CalculateMeanPe(MeanPeRequest{EPS: 2, YearsToProject: 2, ExpectedPeMultiple: 0}); err == nil {
		t.Fatal("expected multiple validation error")
	}
}

func TestCalculateGraham(t *testing.T) {
	service := NewValuationService()
	response, err := service.CalculateGraham(GrahamRequest{
		Price:             15,
		EPS:               2,
		BookValuePerShare: 10,
	})
	if err != nil {
		t.Fatalf("CalculateGraham returned error: %v", err)
	}
	wantGraham := math.Sqrt(22.5 * 2 * 10)
	if !almostEqual(response.GrahamNumber, wantGraham) {
		t.Fatalf("GrahamNumber = %v, want %v", response.GrahamNumber, wantGraham)
	}
	wantUpside := (wantGraham/15 - 1) * 100
	if !almostEqual(response.UpsideDownsidePercentage, wantUpside) {
		t.Fatalf("Upside = %v, want %v", response.UpsideDownsidePercentage, wantUpside)
	}
}

func TestCalculateGrahamRejectsNonPositiveInputs(t *testing.T) {
	service := NewValuationService()
	if _, err := service.CalculateGraham(GrahamRequest{EPS: 0, BookValuePerShare: 10}); err == nil {
		t.Fatal("expected eps validation error")
	}
	if _, err := service.CalculateGraham(GrahamRequest{EPS: 2, BookValuePerShare: -1}); err == nil {
		t.Fatal("expected bvps validation error")
	}
}

func almostEqual(left, right float64) bool {
	return math.Abs(left-right) < 0.000001
}
