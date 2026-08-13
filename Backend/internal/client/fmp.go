package client

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
)

// FMPClient is a reusable HTTP client for Financial Modeling Prep APIs.
type FMPClient struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

// NewFMPClient creates a new FMPClient.
func NewFMPClient(host string, apiKey string) *FMPClient {
	return &FMPClient{
		BaseURL:    host,
		APIKey:     apiKey,
		HTTPClient: &http.Client{},
	}
}

// SearchSymbols searches FMP for symbols matching query. A non-positive limit
// is omitted from the request.
func (c *FMPClient) SearchSymbols(query string, limit int) ([]byte, error) {
	baseURL := fmt.Sprintf("%s/search-symbol", c.BaseURL)
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse FMP URL: %w", err)
	}

	params := u.Query()
	params.Set("query", query)
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	u.RawQuery = params.Encode()

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create FMP request: %w", err)
	}
	req.Header.Set("apikey", c.APIKey)

	slog.Info("Making request to FMP client",
		slog.String("url", u.String()))

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("make FMP request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected FMP status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read FMP response body: %w", err)
	}

	slog.Info("Request was successful",
		slog.String("status", resp.Status))

	return body, nil
}

// GetProfile fetches the FMP company profile for symbol.
func (c *FMPClient) GetProfile(symbol string) ([]byte, error) {
	u, err := url.Parse(fmt.Sprintf("%s/profile", c.BaseURL))
	if err != nil {
		return nil, fmt.Errorf("parse FMP profile URL: %w", err)
	}
	params := u.Query()
	params.Set("symbol", symbol)
	u.RawQuery = params.Encode()

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create FMP profile request: %w", err)
	}
	req.Header.Set("apikey", c.APIKey)

	slog.Info("Making request to FMP client",
		slog.String("url", u.String()))

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("make FMP profile request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected FMP profile status code: %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read FMP profile response body: %w", err)
	}
	slog.Info("Request was successful",
		slog.String("status", resp.Status))
	return body, nil
}
