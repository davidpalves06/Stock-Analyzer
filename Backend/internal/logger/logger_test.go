package logger

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLoggingMiddlewarePreservesResponse(t *testing.T) {
	handler := LoggingMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))
	recording := httptest.NewRecorder()
	handler.ServeHTTP(recording, httptest.NewRequest(http.MethodGet, "/health", nil))
	if recording.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want %d", recording.Code, http.StatusAccepted)
	}
}

func TestNewLogger(t *testing.T) {
	if New() == nil {
		t.Fatal("New returned nil logger")
	}
}
