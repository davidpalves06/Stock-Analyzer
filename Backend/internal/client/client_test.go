package client

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAlphaVantageCall(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("function") != "OVERVIEW" || r.URL.Query().Get("apikey") != "secret" || r.URL.Query().Get("symbol") != "IBM" {
			t.Fatalf("unexpected AlphaVantage query: %s", r.URL.RawQuery)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"symbol":"IBM"}`)
	}))
	defer server.Close()

	client := NewAlphaVantageClient(server.URL, "secret")
	body, err := client.Call("OVERVIEW", map[string]string{"symbol": "IBM"})
	if err != nil {
		t.Fatalf("Call returned error: %v", err)
	}
	if string(body) != `{"symbol":"IBM"}` {
		t.Fatalf("body = %s", body)
	}
}

func TestAlphaVantageCallErrors(t *testing.T) {
	client := NewAlphaVantageClient("%", "secret")
	if _, err := client.Call("OVERVIEW", nil); err == nil {
		t.Fatal("expected URL parse error")
	}

	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	client = NewAlphaVantageClient(server.URL, "secret")
	if _, err := client.Call("OVERVIEW", nil); err == nil || !strings.Contains(err.Error(), "unexpected status code") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFMPClientRequests(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("apikey") != "secret" {
			t.Errorf("missing API key header")
		}
		switch r.URL.Path {
		case "/search-symbol":
			if r.URL.Query().Get("limit") != "5" {
				t.Errorf("limit = %q", r.URL.Query().Get("limit"))
			}
			_, _ = io.WriteString(w, "search")
		case "/profile":
			_, _ = io.WriteString(w, "profile")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewFMPClient(server.URL, "secret")
	for name, call := range map[string]func() ([]byte, error){
		"search":  func() ([]byte, error) { return client.SearchSymbols("IBM", 5) },
		"profile": func() ([]byte, error) { return client.GetProfile("IBM") },
	} {
		t.Run(name, func(t *testing.T) {
			body, err := call()
			if err != nil {
				t.Fatalf("request returned error: %v", err)
			}
			if len(body) == 0 {
				t.Fatal("expected response body")
			}
		})
	}
}

func TestFMPClientErrors(t *testing.T) {
	client := NewFMPClient("%", "secret")
	if _, err := client.SearchSymbols("IBM", 0); err == nil {
		t.Fatal("expected URL parse error")
	}
	if _, err := client.GetProfile("IBM"); err == nil {
		t.Fatal("expected URL parse error")
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()
	client = NewFMPClient(server.URL, "secret")
	if _, err := client.SearchSymbols("IBM", 0); err == nil || !strings.Contains(err.Error(), "unexpected FMP status code") {
		t.Fatalf("unexpected search error: %v", err)
	}
}

func ExampleNewFMPClient() {
	client := NewFMPClient("https://example.test", "key")
	fmt.Println(client.APIKey)
	// Output: key
}
