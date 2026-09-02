package company

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"StockAnalyzer/internal/model"
	"StockAnalyzer/internal/service"
	"StockAnalyzer/internal/token"
)

// ValuationStore persists valuation runs.
type ValuationStore interface {
	Upsert(ctx context.Context, valuation model.Valuation) (model.Valuation, error)
	ListByTicker(ctx context.Context, userID int64, ticker string) ([]model.Valuation, error)
}

// TokenParser validates access tokens.
type TokenParser interface {
	ParseAccessToken(raw string) (token.Claims, error)
}

// Handler owns the HTTP endpoints for company data and valuation.
type Handler struct {
	companyService   *service.CompanyService
	valuationService *service.ValuationService
	valuationStore   ValuationStore
	tokenParser      TokenParser
}

func NewHandler(companyService *service.CompanyService, valuationService *service.ValuationService) (*Handler, error) {
	if companyService == nil {
		return nil, fmt.Errorf("company service is required")
	}
	if valuationService == nil {
		return nil, fmt.Errorf("valuation service is required")
	}
	return &Handler{companyService: companyService, valuationService: valuationService}, nil
}

// NewHandlerWithPersistence creates a handler with valuation persistence support.
func NewHandlerWithPersistence(companyService *service.CompanyService, valuationService *service.ValuationService, valuationStore ValuationStore, tokenParser TokenParser) (*Handler, error) {
	if valuationStore == nil {
		return nil, fmt.Errorf("valuation store is required")
	}
	if tokenParser == nil {
		return nil, fmt.Errorf("token parser is required")
	}
	handler, err := NewHandler(companyService, valuationService)
	if err != nil {
		return nil, err
	}
	handler.valuationStore = valuationStore
	handler.tokenParser = tokenParser
	return handler, nil
}

func (handler *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /company/{ticker}/earnings", handler.EarningsHandler)
	mux.HandleFunc("GET /company/{ticker}/detailed", handler.DetailedCompanyHandler)
	mux.HandleFunc("GET /tradable-companies", handler.TradableCompaniesHandler)
	// Tier 1 — Scenario models (bear/base/bull)
	mux.HandleFunc("POST /valuation-models/dcf", handler.DCFHandler)
	mux.HandleFunc("POST /valuation-models/dcf/scenarios", handler.DCFScenariosHandler)
	mux.HandleFunc("POST /valuation-models/ddm", handler.DDMHandler)
	mux.HandleFunc("POST /valuation-models/ddm/scenarios", handler.DDMScenariosHandler)
	mux.HandleFunc("POST /valuation-models/dni", handler.DNIHandler)
	mux.HandleFunc("POST /valuation-models/dni/scenarios", handler.DNIScenariosHandler)
	mux.HandleFunc("POST /valuation-models/mean-ps", handler.MeanPsHandler)
	mux.HandleFunc("POST /valuation-models/mean-ps/scenarios", handler.MeanPsScenariosHandler)
	mux.HandleFunc("POST /valuation-models/mean-pe", handler.MeanPeHandler)
	mux.HandleFunc("POST /valuation-models/mean-pe/scenarios", handler.MeanPeScenariosHandler)
	mux.HandleFunc("POST /valuation-models/mean-pb", handler.MeanPbHandler)
	mux.HandleFunc("POST /valuation-models/mean-pb/scenarios", handler.MeanPbScenariosHandler)
	mux.HandleFunc("POST /valuation-models/residual-income", handler.ResidualIncomeHandler)
	mux.HandleFunc("POST /valuation-models/residual-income/scenarios", handler.ResidualIncomeScenariosHandler)
	// Tier 2 — Point-estimate only
	mux.HandleFunc("POST /valuation-models/graham", handler.GrahamHandler)
	// Valuation persistence (authenticated)
	mux.HandleFunc("GET /valuations", handler.ListValuationsHandler)
	return mux
}

func (handler *Handler) DCFHandler(w http.ResponseWriter, r *http.Request) {
	var request service.DCFRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid DCF request payload", http.StatusBadRequest)
		return
	}
	response, err := handler.valuationService.CalculateDCF(request)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, response)
}

func (handler *Handler) DDMHandler(w http.ResponseWriter, r *http.Request) {
	var request service.DDMRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid DDM request payload", http.StatusBadRequest)
		return
	}
	response, err := handler.valuationService.CalculateDDM(request)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, response)
}

func (handler *Handler) DNIHandler(w http.ResponseWriter, r *http.Request) {
	var request service.DNIRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid DNI request payload", http.StatusBadRequest)
		return
	}
	response, err := handler.valuationService.CalculateDNI(request)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, response)
}

func (handler *Handler) MeanPsHandler(w http.ResponseWriter, r *http.Request) {
	var request service.MeanPsRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid mean P/S request payload", http.StatusBadRequest)
		return
	}
	response, err := handler.valuationService.CalculateMeanPs(request)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, response)
}

func (handler *Handler) MeanPeHandler(w http.ResponseWriter, r *http.Request) {
	var request service.MeanPeRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid mean P/E request payload", http.StatusBadRequest)
		return
	}
	response, err := handler.valuationService.CalculateMeanPe(request)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, response)
}

func (handler *Handler) MeanPbHandler(w http.ResponseWriter, r *http.Request) {
	var request service.MeanPbRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid mean P/B request payload", http.StatusBadRequest)
		return
	}
	response, err := handler.valuationService.CalculateMeanPb(request)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, response)
}

func (handler *Handler) ResidualIncomeHandler(w http.ResponseWriter, r *http.Request) {
	var request service.ResidualIncomeRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid residual income request payload", http.StatusBadRequest)
		return
	}
	response, err := handler.valuationService.CalculateResidualIncome(request)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, response)
}

func (handler *Handler) GrahamHandler(w http.ResponseWriter, r *http.Request) {
	var request service.GrahamRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid Graham request payload", http.StatusBadRequest)
		return
	}
	response, err := handler.valuationService.CalculateGraham(request)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, response)
}

func (handler *Handler) DCFScenariosHandler(w http.ResponseWriter, r *http.Request) {
	var request service.DCFScenariosRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid DCF scenarios request payload", http.StatusBadRequest)
		return
	}
	response := handler.valuationService.CalculateDCFScenarios(request)
	if len(response.Errors) == 3 {
		http.Error(w, "all DCF scenarios failed", http.StatusBadRequest)
		return
	}
	// Persist latest run if authenticated (ticker via query param, shared + assumptions only)
	handler.tryPersistValuation(r, "dcf",
		map[string]any{"years": request.Base.YearsToProject, "discountRate": request.Base.DiscountRate, "terminalGrowthRate": request.Base.TerminalGrowthRate},
		map[string]any{
			"bear": map[string]any{"revenueGrowthRate": request.Bear.ExpectedRevenueGrowthRate, "fcfMargin": request.Bear.FCFMarginPrediction, "sharesGrowth": request.Bear.ExpectedShareDilution},
			"base": map[string]any{"revenueGrowthRate": request.Base.ExpectedRevenueGrowthRate, "fcfMargin": request.Base.FCFMarginPrediction, "sharesGrowth": request.Base.ExpectedShareDilution},
			"bull": map[string]any{"revenueGrowthRate": request.Bull.ExpectedRevenueGrowthRate, "fcfMargin": request.Bull.FCFMarginPrediction, "sharesGrowth": request.Bull.ExpectedShareDilution},
		},
	)
	writeJSON(w, response)
}

func (handler *Handler) DDMScenariosHandler(w http.ResponseWriter, r *http.Request) {
	var request service.DDMScenariosRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid DDM scenarios request payload", http.StatusBadRequest)
		return
	}
	response := handler.valuationService.CalculateDDMScenarios(request)
	if len(response.Errors) == 3 {
		http.Error(w, "all DDM scenarios failed", http.StatusBadRequest)
		return
	}
	handler.tryPersistValuation(r, "ddm",
		map[string]any{"discountRate": request.Base.DiscountRate},
		map[string]any{
			"bear": map[string]any{"dividendGrowthRate": request.Bear.DividendGrowthRate},
			"base": map[string]any{"dividendGrowthRate": request.Base.DividendGrowthRate},
			"bull": map[string]any{"dividendGrowthRate": request.Bull.DividendGrowthRate},
		},
	)
	writeJSON(w, response)
}

func (handler *Handler) DNIScenariosHandler(w http.ResponseWriter, r *http.Request) {
	var request service.DNIScenariosRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid DNI scenarios request payload", http.StatusBadRequest)
		return
	}
	response := handler.valuationService.CalculateDNIScenarios(request)
	if len(response.Errors) == 3 {
		http.Error(w, "all DNI scenarios failed", http.StatusBadRequest)
		return
	}
	handler.tryPersistValuation(r, "dni",
		map[string]any{"years": request.Base.YearsToProject, "discountRate": request.Base.DiscountRate, "terminalGrowthRate": request.Base.TerminalGrowthRate},
		map[string]any{
			"bear": map[string]any{"revenueGrowthRate": request.Bear.ExpectedRevenueGrowthRate, "netMargin": request.Bear.ExpectedNetMargin, "sharesGrowth": request.Bear.ExpectedShareDilution},
			"base": map[string]any{"revenueGrowthRate": request.Base.ExpectedRevenueGrowthRate, "netMargin": request.Base.ExpectedNetMargin, "sharesGrowth": request.Base.ExpectedShareDilution},
			"bull": map[string]any{"revenueGrowthRate": request.Bull.ExpectedRevenueGrowthRate, "netMargin": request.Bull.ExpectedNetMargin, "sharesGrowth": request.Bull.ExpectedShareDilution},
		},
	)
	writeJSON(w, response)
}

func (handler *Handler) MeanPsScenariosHandler(w http.ResponseWriter, r *http.Request) {
	var request service.MeanPsScenariosRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid mean P/S scenarios request payload", http.StatusBadRequest)
		return
	}
	response := handler.valuationService.CalculateMeanPsScenarios(request)
	if len(response.Errors) == 3 {
		http.Error(w, "all mean P/S scenarios failed", http.StatusBadRequest)
		return
	}
	handler.tryPersistValuation(r, "mean-ps",
		map[string]any{"years": request.Base.YearsToProject},
		map[string]any{
			"bear": map[string]any{"revenueGrowthRate": request.Bear.ExpectedRevenueGrowthRate, "expectedPsMultiple": request.Bear.ExpectedPsMultiple, "sharesGrowth": request.Bear.ExpectedShareDilution},
			"base": map[string]any{"revenueGrowthRate": request.Base.ExpectedRevenueGrowthRate, "expectedPsMultiple": request.Base.ExpectedPsMultiple, "sharesGrowth": request.Base.ExpectedShareDilution},
			"bull": map[string]any{"revenueGrowthRate": request.Bull.ExpectedRevenueGrowthRate, "expectedPsMultiple": request.Bull.ExpectedPsMultiple, "sharesGrowth": request.Bull.ExpectedShareDilution},
		},
	)
	writeJSON(w, response)
}

func (handler *Handler) MeanPeScenariosHandler(w http.ResponseWriter, r *http.Request) {
	var request service.MeanPeScenariosRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid mean P/E scenarios request payload", http.StatusBadRequest)
		return
	}
	response := handler.valuationService.CalculateMeanPeScenarios(request)
	if len(response.Errors) == 3 {
		http.Error(w, "all mean P/E scenarios failed", http.StatusBadRequest)
		return
	}
	handler.tryPersistValuation(r, "mean-pe",
		map[string]any{"years": request.Base.YearsToProject},
		map[string]any{
			"bear": map[string]any{"epsGrowthRate": request.Bear.ExpectedEpsGrowthRate, "expectedPeMultiple": request.Bear.ExpectedPeMultiple},
			"base": map[string]any{"epsGrowthRate": request.Base.ExpectedEpsGrowthRate, "expectedPeMultiple": request.Base.ExpectedPeMultiple},
			"bull": map[string]any{"epsGrowthRate": request.Bull.ExpectedEpsGrowthRate, "expectedPeMultiple": request.Bull.ExpectedPeMultiple},
		},
	)
	writeJSON(w, response)
}

func (handler *Handler) MeanPbScenariosHandler(w http.ResponseWriter, r *http.Request) {
	var request service.MeanPbScenariosRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid mean P/B scenarios request payload", http.StatusBadRequest)
		return
	}
	response := handler.valuationService.CalculateMeanPbScenarios(request)
	if len(response.Errors) == 3 {
		http.Error(w, "all mean P/B scenarios failed", http.StatusBadRequest)
		return
	}
	handler.tryPersistValuation(r, "mean-pb",
		map[string]any{"years": request.Base.YearsToProject},
		map[string]any{
			"bear": map[string]any{"bookGrowthRate": request.Bear.ExpectedBookGrowthRate, "expectedPbMultiple": request.Bear.ExpectedPbMultiple},
			"base": map[string]any{"bookGrowthRate": request.Base.ExpectedBookGrowthRate, "expectedPbMultiple": request.Base.ExpectedPbMultiple},
			"bull": map[string]any{"bookGrowthRate": request.Bull.ExpectedBookGrowthRate, "expectedPbMultiple": request.Bull.ExpectedPbMultiple},
		},
	)
	writeJSON(w, response)
}

func (handler *Handler) ResidualIncomeScenariosHandler(w http.ResponseWriter, r *http.Request) {
	var request service.ResidualIncomeScenariosRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid residual income scenarios request payload", http.StatusBadRequest)
		return
	}
	response := handler.valuationService.CalculateResidualIncomeScenarios(request)
	if len(response.Errors) == 3 {
		http.Error(w, "all residual income scenarios failed", http.StatusBadRequest)
		return
	}
	handler.tryPersistValuation(r, "residual-income",
		map[string]any{"years": request.Base.YearsToProject, "costOfEquity": request.Base.CostOfEquity, "terminalGrowthRate": request.Base.TerminalGrowthRate, "dividendPayoutRatio": request.Base.DividendPayoutRatio},
		map[string]any{
			"bear": map[string]any{"returnOnEquity": request.Bear.ReturnOnEquity},
			"base": map[string]any{"returnOnEquity": request.Base.ReturnOnEquity},
			"bull": map[string]any{"returnOnEquity": request.Bull.ReturnOnEquity},
		},
	)
	writeJSON(w, response)
}

func (handler *Handler) ListValuationsHandler(w http.ResponseWriter, r *http.Request) {
	if handler.valuationStore == nil || handler.tokenParser == nil {
		http.Error(w, "valuation store not configured", http.StatusInternalServerError)
		return
	}
	userID, ok := handler.userIDFromRequest(r)
	if !ok {
		http.Error(w, "authentication required", http.StatusUnauthorized)
		return
	}
	ticker := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("ticker")))
	if ticker == "" {
		http.Error(w, "ticker query parameter is required", http.StatusBadRequest)
		return
	}
	valuations, err := handler.valuationStore.ListByTicker(r.Context(), userID, ticker)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to list valuations: %v", err), http.StatusInternalServerError)
		return
	}
	result := make(map[string]map[string]any)
	for _, v := range valuations {
		var shared any
		var assumptions any
		_ = json.Unmarshal(v.Shared, &shared)
		_ = json.Unmarshal(v.Assumptions, &assumptions)
		result[v.ModelType] = map[string]any{
			"shared":      shared,
			"assumptions": assumptions,
			"updatedAt":   v.UpdatedAt,
		}
	}
	writeJSON(w, result)
}

func (handler *Handler) userIDFromRequest(r *http.Request) (int64, bool) {
	if handler.tokenParser == nil {
		return 0, false
	}
	cookie, err := r.Cookie("access_token")
	if err != nil {
		return 0, false
	}
	claims, err := handler.tokenParser.ParseAccessToken(cookie.Value)
	if err != nil {
		return 0, false
	}
	return claims.UserID, true
}

func (handler *Handler) tryPersistValuation(r *http.Request, modelType string, shared, assumptions any) {
	if handler.valuationStore == nil || handler.tokenParser == nil {
		return
	}
	userID, ok := handler.userIDFromRequest(r)
	if !ok {
		return
	}
	ticker := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("ticker")))
	if ticker == "" {
		return
	}
	sharedBytes, err := json.Marshal(shared)
	if err != nil {
		return
	}
	assumptionsBytes, err := json.Marshal(assumptions)
	if err != nil {
		return
	}
	valuation := model.Valuation{
		UserID:      userID,
		Ticker:      ticker,
		ModelType:   modelType,
		Shared:      sharedBytes,
		Assumptions: assumptionsBytes,
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = handler.valuationStore.Upsert(ctx, valuation)
	}()
}

func (handler *Handler) EarningsHandler(w http.ResponseWriter, r *http.Request) {
	ticker := r.PathValue("ticker")
	slog.Info("handling earnings request", "ticker", ticker)
	if ticker == "" {
		http.Error(w, "missing ticker parameter", http.StatusBadRequest)
		return
	}
	earnings, err := handler.companyService.GetAndSaveEarnings(ticker)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to get company earnings: %v", err), http.StatusInternalServerError)
		return
	}
	writeJSON(w, earnings)
}

func (handler *Handler) DetailedCompanyHandler(w http.ResponseWriter, r *http.Request) {
	ticker := r.PathValue("ticker")
	slog.Info("handling detailed company request", "ticker", ticker)
	if ticker == "" {
		http.Error(w, "missing ticker parameter", http.StatusBadRequest)
		return
	}
	company, err := handler.companyService.GetDetailedCompany(ticker)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to get detailed company data: %v", err), http.StatusInternalServerError)
		return
	}
	writeJSON(w, company)
}

func (handler *Handler) TradableCompaniesHandler(w http.ResponseWriter, r *http.Request) {
	tickerFilter := r.URL.Query().Get("ticker")
	maxResults := 0
	if value := r.URL.Query().Get("maxResults"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed <= 0 {
			http.Error(w, "maxResults must be a positive integer", http.StatusBadRequest)
			return
		}
		maxResults = parsed
	}
	companies, err := handler.companyService.GetTradableCompaniesWithLimit(tickerFilter, maxResults)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to get tradable companies: %v", err), http.StatusInternalServerError)
		return
	}
	writeJSON(w, companies)
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(value)
}
