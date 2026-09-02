package token

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestNewManagerValidatesInput(t *testing.T) {
	if _, err := NewManager("", 15*time.Minute, 24*time.Hour); err == nil {
		t.Fatal("expected empty secret error")
	}
	if _, err := NewManager("secret", 0, 24*time.Hour); err == nil {
		t.Fatal("expected non-positive access ttl error")
	}
	if _, err := NewManager("secret", 24*time.Hour, 15*time.Minute); err == nil {
		t.Fatal("expected refresh ttl shorter than access ttl error")
	}
}

func TestCreateSessionIssuesAccessAndRefreshTokens(t *testing.T) {
	manager, err := NewManager("test-secret", 15*time.Minute, 24*time.Hour)
	if err != nil {
		t.Fatalf("NewManager returned error: %v", err)
	}

	session, err := manager.CreateSession(1, "alice", "alice@example.com")
	if err != nil {
		t.Fatalf("CreateSession returned error: %v", err)
	}
	if session.AccessToken == "" || session.RefreshToken == "" || session.AccessToken == session.RefreshToken {
		t.Fatalf("unexpected session: %+v", session)
	}
	if session.AccessMaxAge != 15*60 || session.RefreshMaxAge != 24*3600 {
		t.Fatalf("unexpected cookie max ages: %+v", session)
	}

	for name, raw := range map[string]string{
		"access":  session.AccessToken,
		"refresh": session.RefreshToken,
	} {
		t.Run(name, func(t *testing.T) {
			if strings.Count(raw, ".") != 2 {
				t.Fatalf("unexpected token: %q", raw)
			}
			claims, err := manager.Parse(raw)
			if err != nil {
				t.Fatalf("Parse returned error: %v", err)
			}
			if claims.UserID != 1 || claims.Username != "alice" || claims.Email != "alice@example.com" {
				t.Fatalf("unexpected claims: %+v", claims)
			}
		})
	}
}

func TestAccessTokenExpiresBeforeRefreshToken(t *testing.T) {
	manager, _ := NewManager("secret", 15*time.Minute, 24*time.Hour)
	session, err := manager.CreateSession(1, "alice", "alice@example.com")
	if err != nil {
		t.Fatalf("CreateSession returned error: %v", err)
	}

	accessClaims, err := manager.Parse(session.AccessToken)
	if err != nil {
		t.Fatalf("Parse access token returned error: %v", err)
	}
	refreshClaims, err := manager.Parse(session.RefreshToken)
	if err != nil {
		t.Fatalf("Parse refresh token returned error: %v", err)
	}
	if !accessClaims.ExpiresAt.Time.Before(refreshClaims.ExpiresAt.Time) {
		t.Fatal("access token should expire before refresh token")
	}
}

func TestTokensAreTyped(t *testing.T) {
	manager, _ := NewManager("secret", 15*time.Minute, 24*time.Hour)
	session, err := manager.CreateSession(1, "alice", "alice@example.com")
	if err != nil {
		t.Fatalf("CreateSession returned error: %v", err)
	}

	accessClaims, err := manager.ParseAccessToken(session.AccessToken)
	if err != nil {
		t.Fatalf("ParseAccessToken returned error: %v", err)
	}
	if accessClaims.Type != AccessType {
		t.Fatalf("access token type = %q, want %q", accessClaims.Type, AccessType)
	}

	refreshClaims, err := manager.ParseRefreshToken(session.RefreshToken)
	if err != nil {
		t.Fatalf("ParseRefreshToken returned error: %v", err)
	}
	if refreshClaims.Type != RefreshType {
		t.Fatalf("refresh token type = %q, want %q", refreshClaims.Type, RefreshType)
	}

	if _, err := manager.ParseRefreshToken(session.AccessToken); err == nil {
		t.Fatal("expected access token to be rejected as a refresh token")
	}
	if _, err := manager.ParseAccessToken(session.RefreshToken); err == nil {
		t.Fatal("expected refresh token to be rejected as an access token")
	}
}

func TestParseRejectsWrongSecret(t *testing.T) {
	manager, _ := NewManager("secret", 15*time.Minute, 24*time.Hour)
	session, err := manager.CreateSession(1, "alice", "alice@example.com")
	if err != nil {
		t.Fatalf("CreateSession returned error: %v", err)
	}

	other, _ := NewManager("different-secret", 15*time.Minute, 24*time.Hour)
	if _, err := other.Parse(session.AccessToken); err == nil {
		t.Fatal("expected signature validation error")
	}
}

func TestParseRejectsExpiredToken(t *testing.T) {
	manager, _ := NewManager("secret", 15*time.Minute, 24*time.Hour)
	raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		UserID:   1,
		Username: "alice",
		Email:    "alice@example.com",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
		},
	}).SignedString([]byte("secret"))
	if err != nil {
		t.Fatalf("Signing token returned error: %v", err)
	}

	if _, err := manager.Parse(raw); err == nil {
		t.Fatal("expected expired token error")
	}
}

func TestParseRejectsMalformedToken(t *testing.T) {
	manager, _ := NewManager("secret", 15*time.Minute, 24*time.Hour)
	if _, err := manager.Parse("not-a-token"); err == nil {
		t.Fatal("expected malformed token error")
	}
}
