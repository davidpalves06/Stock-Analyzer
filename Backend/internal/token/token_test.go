package token

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestNewManagerValidatesInput(t *testing.T) {
	if _, err := NewManager("", time.Hour); err == nil {
		t.Fatal("expected empty secret error")
	}
	if _, err := NewManager("secret", 0); err == nil {
		t.Fatal("expected non-positive ttl error")
	}
}

func TestGenerateAndParse(t *testing.T) {
	manager, err := NewManager("test-secret", time.Hour)
	if err != nil {
		t.Fatalf("NewManager returned error: %v", err)
	}

	raw, err := manager.Generate("alice", "alice@example.com")
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	if raw == "" || strings.Count(raw, ".") != 2 {
		t.Fatalf("unexpected token: %q", raw)
	}

	claims, err := manager.Parse(raw)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if claims.Username != "alice" || claims.Email != "alice@example.com" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestParseRejectsWrongSecret(t *testing.T) {
	manager, _ := NewManager("secret", time.Hour)
	raw, err := manager.Generate("alice", "alice@example.com")
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	other, _ := NewManager("different-secret", time.Hour)
	if _, err := other.Parse(raw); err == nil {
		t.Fatal("expected signature validation error")
	}
}

func TestParseRejectsExpiredToken(t *testing.T) {
	manager, _ := NewManager("secret", time.Hour)
	raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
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
	manager, _ := NewManager("secret", time.Hour)
	if _, err := manager.Parse("not-a-token"); err == nil {
		t.Fatal("expected malformed token error")
	}
}
