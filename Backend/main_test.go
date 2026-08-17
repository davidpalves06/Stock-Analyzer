package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewHTTPHandlerComposesDomainHandlers(t *testing.T) {
	domainHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	})
	recording := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/valuation-models/dcf", strings.NewReader(`{"yearsToProject":0}`))
	newHTTPHandler(domainHandler, http.NotFoundHandler()).ServeHTTP(recording, request)
	if recording.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recording.Code, http.StatusBadRequest)
	}
	if recording.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatal("expected CORS middleware to be installed")
	}
}

func TestRunServerReturnsListenError(t *testing.T) {
	err := runServer("invalid-address", http.NotFoundHandler())
	if err == nil {
		t.Fatal("expected listen error")
	}
}
