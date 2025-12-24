// Package redditinsights provides a Go client for the Reddit Insights API.
package redditinsights

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	defaultBaseURL = "https://reddit-insights.com"
	defaultTimeout = 30 * time.Second
	userAgent      = "reddit-insights-go/1.0.0"
)

// Client is the Reddit Insights API client.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// ClientOption is a function that configures the client.
type ClientOption func(*Client)

// WithBaseURL sets a custom base URL.
func WithBaseURL(baseURL string) ClientOption {
	return func(c *Client) {
		c.baseURL = baseURL
	}
}

// WithTimeout sets a custom timeout.
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *Client) {
		c.httpClient.Timeout = timeout
	}
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

// NewClient creates a new Reddit Insights API client.
func NewClient(apiKey string, opts ...ClientOption) *Client {
	c := &Client{
		apiKey:  apiKey,
		baseURL: defaultBaseURL,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

func (c *Client) doRequest(method, endpoint string, params url.Values, body interface{}) ([]byte, error) {
	fullURL := c.baseURL + endpoint

	if params != nil && len(params) > 0 {
		fullURL += "?" + params.Encode()
	}

	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequest(method, fullURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if err := c.handleStatusCode(resp.StatusCode, respBody); err != nil {
		return nil, err
	}

	return respBody, nil
}

func (c *Client) handleStatusCode(statusCode int, body []byte) error {
	if statusCode >= 200 && statusCode < 300 {
		return nil
	}

	var errResp struct {
		Error string `json:"error"`
	}
	json.Unmarshal(body, &errResp)
	msg := errResp.Error
	if msg == "" {
		msg = "Unknown error"
	}

	switch statusCode {
	case 401:
		return &AuthenticationError{Message: msg}
	case 429:
		return &RateLimitError{Message: msg}
	case 400:
		return &ValidationError{Message: msg}
	default:
		return &APIError{StatusCode: statusCode, Message: msg}
	}
}

// SemanticSearch performs AI-powered semantic search on Reddit conversations.
func (c *Client) SemanticSearch(query string, limit int) (*SemanticSearchResponse, error) {
	if limit <= 0 {
		limit = 20
	}

	body := map[string]interface{}{
		"query": query,
		"limit": limit,
	}

	respBody, err := c.doRequest("POST", "/api/v1/search/semantic", nil, body)
	if err != nil {
		return nil, err
	}

	var result SemanticSearchResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// VectorSearchOptions contains options for vector search.
type VectorSearchOptions struct {
	Query     string
	Limit     int
	StartDate string
	EndDate   string
}

