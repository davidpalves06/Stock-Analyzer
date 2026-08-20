package middleware

import (
	"context"
	"net/http"

	"StockAnalyzer/internal/token"
)

type contextKey struct{}

var claimsContextKey = contextKey{}

// TokenParser validates access tokens presented by authenticated requests.
type TokenParser interface {
	ParseAccessToken(raw string) (token.Claims, error)
}

// Authentication rejects requests without a valid access token cookie.
func Authentication(parser TokenParser) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie("access_token")
			if err != nil {
				http.Error(w, "authentication required", http.StatusUnauthorized)
				return
			}
			claims, err := parser.ParseAccessToken(cookie.Value)
			if err != nil {
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), claimsContextKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ClaimsFrom returns the authenticated user's claims from the request context.
func ClaimsFrom(ctx context.Context) (token.Claims, bool) {
	claims, ok := ctx.Value(claimsContextKey).(token.Claims)
	return claims, ok
}
