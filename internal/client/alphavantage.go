package client

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
)

// AlphaVantageClient is a reusable HTTP client for AlphaVantage APIs
type AlphaVantageClient struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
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
	log.Printf("Making request to: %s", u.String())
	resp, err := c.HTTPClient.Get("https://www.alphavantage.co/query?function=LISTING_STATUS&apikey=demo")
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

	log.Printf("Request was successful to: %s", resp.Status)

	return body, nil
}
