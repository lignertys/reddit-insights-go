package redditinsights

import (
	"encoding/json"
	"fmt"
	"net/url"
)

// VectorSearch performs vector similarity search on Reddit posts.
func (c *Client) VectorSearch(opts VectorSearchOptions) (*VectorSearchResponse, error) {
	if opts.Limit <= 0 {
		opts.Limit = 30
	}

	body := map[string]interface{}{
		"query": opts.Query,
		"limit": opts.Limit,
	}
	if opts.StartDate != "" {
		body["start_date"] = opts.StartDate
	}
	if opts.EndDate != "" {
		body["end_date"] = opts.EndDate
	}

	respBody, err := c.doRequest("POST", "/api/v1/search/vector", nil, body)
	if err != nil {
		return nil, err
	}

	var result VectorSearchResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// TrendsOptions contains options for getting trends.
type TrendsOptions struct {
	StartDate string
	EndDate   string
	Limit     int
}

// GetTrends discovers trending topics on Reddit.
func (c *Client) GetTrends(opts TrendsOptions) (*TrendsResponse, error) {
	if opts.Limit <= 0 {
		opts.Limit = 20
	}

	body := map[string]interface{}{
		"limit": opts.Limit,
	}
	if opts.StartDate != "" {
		body["start_date"] = opts.StartDate
	}
	if opts.EndDate != "" {
		body["end_date"] = opts.EndDate
	}

	respBody, err := c.doRequest("POST", "/api/v1/trends", nil, body)
	if err != nil {
		return nil, err
	}

	var result TrendsResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// ListSonars gets all monitoring sonars. This endpoint is FREE.
func (c *Client) ListSonars() (*SonarsResponse, error) {
	respBody, err := c.doRequest("GET", "/api/v1/sonars", nil, nil)
	if err != nil {
		return nil, err
	}

	var result SonarsResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// CreateSonarOptions contains options for creating a sonar.
type CreateSonarOptions struct {
	Name         string                 `json:"name"`
	Query        string                 `json:"query"`
	Description  string                 `json:"description,omitempty"`
	Schedule     string                 `json:"schedule,omitempty"`
	Triggers     map[string]interface{} `json:"triggers,omitempty"`
	NotifyEmail  bool                   `json:"notifyEmail"`
	NotifySlack  bool                   `json:"notifySlack"`
	SlackWebhook string                 `json:"slackWebhook,omitempty"`
}

// CreateSonar creates a new monitoring sonar. This endpoint is FREE.
func (c *Client) CreateSonar(opts CreateSonarOptions) (*CreateSonarResponse, error) {
	if opts.Schedule == "" {
		opts.Schedule = "daily"
	}

	respBody, err := c.doRequest("POST", "/api/v1/sonars", nil, opts)
	if err != nil {
		return nil, err
	}

	var result CreateSonarResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetSonarExecutions gets execution history for a sonar. This endpoint is FREE.
func (c *Client) GetSonarExecutions(sonarID string, limit, offset int) (*ExecutionsResponse, error) {
	if limit <= 0 {
		limit = 50
	}

	params := url.Values{}
	params.Set("limit", fmt.Sprintf("%d", limit))
	params.Set("offset", fmt.Sprintf("%d", offset))

	respBody, err := c.doRequest("GET", "/api/v1/sonars/"+sonarID+"/executions", params, nil)
	if err != nil {
		return nil, err
	}

	var result ExecutionsResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetExecutionDetail gets detailed results from a sonar execution. This endpoint is FREE.
func (c *Client) GetExecutionDetail(executionID string) (*ExecutionDetailResponse, error) {
	respBody, err := c.doRequest("GET", "/api/v1/sonars/executions/"+executionID, nil, nil)
	if err != nil {
		return nil, err
	}

	var result ExecutionDetailResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

