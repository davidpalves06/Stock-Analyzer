package company

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"StockAnalyzer/internal/service"
)

func TestNewHandlerValidatesDependencies(t *testing.T) {
	if _, err := NewHandler(nil, service.NewValuationService()); err == nil {
		t.Fatal("expected company service error")
	}
	if _, err := NewHandler(&service.CompanyService{}, nil); err == nil {
		t.Fatal("expected valuation service error")
	}
}

func TestCompanyHandlerRoutesAndValidation(t *testing.T) {
	handler, err := NewHandler(&service.CompanyService{}, service.NewValuationService())
	if err != nil {
		t.Fatalf("NewHandler returned error: %v", err)
	}

	tests := []struct {
		name string
		path string
		body string
	}{
		{name: "DCF", path: "/valuation-models/dcf", body: `{`},
		{name: "DDM", path: "/valuation-models/ddm", body: `{`},
		{name: "DNI", path: "/valuation-models/dni", body: `{`},
		{name: "mean-ps", path: "/valuation-models/mean-ps", body: `{`},
		{name: "mean-pe", path: "/valuation-models/mean-pe", body: `{`},
		{name: "mean-pb", path: "/valuation-models/mean-pb", body: `{`},
		{name: "residual-income", path: "/valuation-models/residual-income", body: `{`},
		{name: "graham", path: "/valuation-models/graham", body: `{`},
		{name: "DCF scenarios", path: "/valuation-models/dcf/scenarios", body: `{`},
		{name: "DDM scenarios", path: "/valuation-models/ddm/scenarios", body: `{`},
		{name: "DNI scenarios", path: "/valuation-models/dni/scenarios", body: `{`},
		{name: "mean-ps scenarios", path: "/valuation-models/mean-ps/scenarios", body: `{`},
		{name: "mean-pe scenarios", path: "/valuation-models/mean-pe/scenarios", body: `{`},
		{name: "mean-pb scenarios", path: "/valuation-models/mean-pb/scenarios", body: `{`},
		{name: "residual-income scenarios", path: "/valuation-models/residual-income/scenarios", body: `{`},
		{name: "tradable limit", path: "/tradable-companies?maxResults=invalid"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recording := httptest.NewRecorder()
			method := http.MethodGet
			if test.body != "" {
				method = http.MethodPost
			}
			request := httptest.NewRequest(method, test.path, bytes.NewBufferString(test.body))
			handler.Routes().ServeHTTP(recording, request)
			if recording.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want bad request", recording.Code)
			}
		})
	}
	for name, endpoint := range map[string]http.HandlerFunc{
		"earnings": handler.EarningsHandler,
		"detailed": handler.DetailedCompanyHandler,
	} {
		t.Run(name+" missing ticker", func(t *testing.T) {
			recording := httptest.NewRecorder()
			endpoint(recording, httptest.NewRequest(http.MethodGet, "/", nil))
			if recording.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want bad request", recording.Code)
			}
		})
	}
}
