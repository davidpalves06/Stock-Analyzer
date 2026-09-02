package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORSMiddleware(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})
	handler := CORSMiddleware(next)

	recording := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	handler.ServeHTTP(recording, request)

	if recording.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", recording.Code, http.StatusCreated)
	}
	if recording.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Fatalf("missing CORS origin header")
	}
}

func TestCORSMiddlewareOptions(t *testing.T) {
	recording := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodOptions, "/", nil)
	CORSMiddleware(http.NotFoundHandler()).ServeHTTP(recording, request)
	if recording.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", recording.Code, http.StatusNoContent)
	}
}
