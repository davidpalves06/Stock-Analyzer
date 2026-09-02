package token

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	// AccessType is the claim value for short-lived access tokens.
	AccessType = "access"
	// RefreshType is the claim value for long-lived refresh tokens.
	RefreshType = "refresh"
)

// Claims are the identity claims embedded in authentication tokens.
type Claims struct {
	UserID   int64  `json:"userID"`
	Type     string `json:"type"`
	Username string `json:"username"`
	Email    string `json:"email"`
	jwt.RegisteredClaims
}

// Session is the pair of tokens issued on authentication.
type Session struct {
	AccessToken   string
	RefreshToken  string
	AccessMaxAge  int
	RefreshMaxAge int
}

// Manager signs and verifies authentication tokens.
type Manager struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewManager(secret string, accessTTL, refreshTTL time.Duration) (*Manager, error) {
	if secret == "" {
		return nil, errors.New("jwt secret is required")
	}
	if accessTTL <= 0 {
		return nil, errors.New("jwt access ttl must be positive")
	}
	if refreshTTL <= accessTTL {
		return nil, errors.New("jwt refresh ttl must be greater than access ttl")
	}
	return &Manager{secret: []byte(secret), accessTTL: accessTTL, refreshTTL: refreshTTL}, nil
}

// CreateSession signs a short-lived access token and a long-lived refresh token.
func (manager *Manager) CreateSession(userID int64, username, email string) (Session, error) {
	access, err := manager.generate(userID, username, email, AccessType, manager.accessTTL)
	if err != nil {
		return Session{}, err
	}
	refresh, err := manager.generate(userID, username, email, RefreshType, manager.refreshTTL)
	if err != nil {
		return Session{}, err
	}
	return Session{
		AccessToken:   access,
		RefreshToken:  refresh,
		AccessMaxAge:  int(manager.accessTTL.Seconds()),
		RefreshMaxAge: int(manager.refreshTTL.Seconds()),
	}, nil
}

func (manager *Manager) generate(userID int64, username, email, tokenType string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID:   userID,
		Type:     tokenType,
		Username: username,
		Email:    email,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(manager.secret)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}
	return signed, nil
}

func (manager *Manager) Parse(raw string) (Claims, error) {
	return manager.parse(raw, "")
}

// ParseAccessToken validates that raw is a signed, unexpired access token.
func (manager *Manager) ParseAccessToken(raw string) (Claims, error) {
	return manager.parse(raw, AccessType)
}

// ParseRefreshToken validates that raw is a signed, unexpired refresh token.
func (manager *Manager) ParseRefreshToken(raw string) (Claims, error) {
	return manager.parse(raw, RefreshType)
}

func (manager *Manager) parse(raw, expectedType string) (Claims, error) {
	var claims Claims
	parsed, err := jwt.ParseWithClaims(raw, &claims, func(parsed *jwt.Token) (any, error) {
		if parsed.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %v", parsed.Method.Alg())
		}
		return manager.secret, nil
	})
	if err != nil {
		return Claims{}, fmt.Errorf("parse token: %w", err)
	}
	if !parsed.Valid {
		return Claims{}, errors.New("invalid token")
	}
	if expectedType != "" && claims.Type != expectedType {
		return Claims{}, fmt.Errorf("unexpected token type: %q", claims.Type)
	}
	return claims, nil
}
