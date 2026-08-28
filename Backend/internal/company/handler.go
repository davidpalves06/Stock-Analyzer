package company

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"StockAnalyzer/internal/service"
)

// Handler owns the HTTP endpoints for company data and valuation.
type Handler struct {
	companyService   *service.CompanyService
	valuationService *service.ValuationService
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
	writeJSON(w, response)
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
