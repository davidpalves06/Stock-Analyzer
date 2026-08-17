package database

import (
	"net/url"
	"testing"

	"StockAnalyzer/internal/config"
)

func TestConnectionString(t *testing.T) {
	connection := connectionString(config.DatabaseConfig{
		Host: "localhost", Port: 5432, User: "user@example", Password: "p@ss word", Name: "stock analyzer", SSLMode: "require",
	})
	parsed, err := url.Parse(connection)
	if err != nil {
		t.Fatalf("parse connection string: %v", err)
	}
	if parsed.Scheme != "postgres" || parsed.Host != "localhost:5432" || parsed.Path != "/stock analyzer" || parsed.Query().Get("sslmode") != "require" {
		t.Fatalf("unexpected connection string: %s", connection)
	}
	username := parsed.User.Username()
	password, _ := parsed.User.Password()
	if username != "user@example" || password != "p@ss word" {
		t.Fatalf("unexpected credentials: %q/%q", username, password)
	}
}
