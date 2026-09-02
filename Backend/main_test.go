package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"StockAnalyzer/internal/token"
)

func TestNewHTTPHandlerComposesDomainHandlers(t *testing.T) {
	domainHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	})
	tokens, err := token.NewManager("test-secret", 15*time.Minute, 24*time.Hour)
	if err != nil {
		t.Fatalf("NewManager returned error: %v", err)
	}
	session, err := tokens.CreateSession(1, "alice", "alice@example.com")
	if err != nil {
		t.Fatalf("CreateSession returned error: %v", err)
	}

	recording := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/valuation-models/dcf", strings.NewReader(`{"yearsToProject":0}`))
	request.AddCookie(&http.Cookie{Name: "access_token", Value: session.AccessToken})
	newHTTPHandler(domainHandler, http.NotFoundHandler(), tokens).ServeHTTP(recording, request)
	if recording.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recording.Code, http.StatusBadRequest)
	}
	if recording.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Fatal("expected CORS middleware to be installed")
	}
}

func TestRunServerReturnsListenError(t *testing.T) {
	err := runServer("invalid-address", http.NotFoundHandler())
	if err == nil {
		t.Fatal("expected listen error")
	}
}
