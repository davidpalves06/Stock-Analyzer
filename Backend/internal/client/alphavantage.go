package client

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"sync"
	"time"
)

const alphaVantageRequestInterval = time.Second

// AlphaVantageClient is a reusable HTTP client for AlphaVantage APIs
type AlphaVantageClient struct {
	BaseURL       string
	APIKey        string
	HTTPClient    *http.Client
	rateMu        sync.Mutex
	lastRequestAt time.Time
}

// NewAlphaVantageClient creates a new AlphaVantageClient
func NewAlphaVantageClient(apiKey string) *AlphaVantageClient {
	return &AlphaVantageClient{
		BaseURL:    "https://www.alphavantage.co/query",
		APIKey:     apiKey,
		HTTPClient: &http.Client{},
	}
}

// Call gets data from AlphaVantage with specific query parameters
func (c *AlphaVantageClient) Call(function string, extraParams map[string]string) ([]byte, error) {
	u, err := url.Parse(c.BaseURL)
	if err != nil {
		return nil, err
	}

	q := u.Query()
	q.Set("function", function)
	q.Set("apikey", c.APIKey)
	for k, v := range extraParams {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()
	c.waitForRateLimit()
	slog.Info("Making request to Alpha vantage client",
		slog.String("url", u.String()))
	resp, err := c.HTTPClient.Get(u.String())
	c.recordRequestTime()
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	slog.Info("Request was successful",
		slog.String("status", resp.Status))

	return body, nil
}

// waitForRateLimit waits until one second has elapsed since the previous
// response. It keeps the mutex locked until recordRequestTime is called so
// concurrent callers cannot start requests during the current request.
func (c *AlphaVantageClient) waitForRateLimit() {
	c.rateMu.Lock()

	if !c.lastRequestAt.IsZero() {
		elapsed := time.Since(c.lastRequestAt)
		if elapsed < alphaVantageRequestInterval {
			time.Sleep(alphaVantageRequestInterval - elapsed)
		}
	}
}

// recordRequestTime records when the upstream returned and releases the
// limiter for the next caller. Failed requests also consume the rate-limit
// interval because the request was sent upstream.
func (c *AlphaVantageClient) recordRequestTime() {
	c.lastRequestAt = time.Now()
	c.rateMu.Unlock()
}
