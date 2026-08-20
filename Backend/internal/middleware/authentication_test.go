package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"StockAnalyzer/internal/token"
)

type fakeTokenParser struct {
	claims token.Claims
	err    error
}

func (parser fakeTokenParser) ParseAccessToken(_ string) (token.Claims, error) {
	if parser.err != nil {
		return token.Claims{}, parser.err
	}
	return parser.claims, nil
}

func TestAuthenticationAllowsValidToken(t *testing.T) {
	parser := fakeTokenParser{claims: token.Claims{Type: token.AccessType, Username: "alice", Email: "alice@example.com"}}
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := ClaimsFrom(r.Context())
		if !ok || claims.Username != "alice" || claims.Email != "alice@example.com" {
			t.Fatalf("unexpected claims in context: %+v, ok=%v", claims, ok)
		}
		w.WriteHeader(http.StatusOK)
	})

	recording := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/company/apple", nil)
	request.AddCookie(&http.Cookie{Name: "access_token", Value: "valid-token"})
	Authentication(parser)(next).ServeHTTP(recording, request)

	if recording.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recording.Code, http.StatusOK)
	}
}

func TestAuthenticationRejectsMissingToken(t *testing.T) {
	recording := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/company/apple", nil)
	Authentication(fakeTokenParser{})(http.NotFoundHandler()).ServeHTTP(recording, request)

	if recording.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recording.Code, http.StatusUnauthorized)
	}
}

func TestAuthenticationRejectsInvalidToken(t *testing.T) {
	parser := fakeTokenParser{err: errors.New("invalid token")}
	recording := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/company/apple", nil)
	request.AddCookie(&http.Cookie{Name: "access_token", Value: "invalid"})
	Authentication(parser)(http.NotFoundHandler()).ServeHTTP(recording, request)

	if recording.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recording.Code, http.StatusUnauthorized)
	}
}
