# Reddit Insights Go SDK

Official Go SDK for the Reddit Insights API. Analyze Reddit conversations with AI-powered semantic search.

## Installation

```bash
go get github.com/lignertys/reddit-insights-go/redditinsights
```

## Quick Start

```go
package main

import (
    "fmt"
    "log"

    "github.com/lignertys/reddit-insights-go/redditinsights"
)

func main() {
    // Initialize the client
    client := redditinsights.NewClient("YOUR_API_KEY")

    // Semantic search
    results, err := client.SemanticSearch(
        "What do young people complain about banking apps?",
        20,
    )
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Found %d results\n", results.Data.Total)

    // Vector search with date filters
    vectorResults, err := client.VectorSearch(redditinsights.VectorSearchOptions{
        Query:     "electric vehicle charging",
        Limit:     30,
        StartDate: "2025-01-01",
        EndDate:   "2025-01-31",
    })

    // Get trending topics
    trends, err := client.GetTrends(redditinsights.TrendsOptions{
        StartDate: "2025-01-01",
        EndDate:   "2025-01-31",
        Limit:     20,
    })
}
```

## Sonar Management (FREE Endpoints)

Sonars allow you to monitor Reddit conversations and receive alerts.

```go
// List all sonars
sonars, err := client.ListSonars()

// Create a new sonar
sonar, err := client.CreateSonar(redditinsights.CreateSonarOptions{
    Name:        "Product Feedback Monitor",
    Query:       "What do users think about our product?",
    Description: "Track product feedback",
    Schedule:    "daily",
    Triggers: map[string]interface{}{
        "keywords":    []string{"bug", "issue", "problem"},
        "sentiment":   "negative",
        "minNewPosts": 5,
    },
    NotifyEmail: true,
})

// Get sonar execution history
executions, err := client.GetSonarExecutions("sonar_123", 50, 0)

// Get detailed execution results
detail, err := client.GetExecutionDetail("exec_789")
```

## Client Options

```go
// With custom base URL
client := redditinsights.NewClient(
    "YOUR_API_KEY",
    redditinsights.WithBaseURL("https://custom-api.example.com"),
)

// With custom timeout
client := redditinsights.NewClient(
    "YOUR_API_KEY",
    redditinsights.WithTimeout(60 * time.Second),
)

// With custom HTTP client
httpClient := &http.Client{
    Transport: &http.Transport{
        MaxIdleConns: 10,
    },
}
client := redditinsights.NewClient(
    "YOUR_API_KEY",
    redditinsights.WithHTTPClient(httpClient),
)
```

## Error Handling

```go
import (
    "errors"
    "github.com/lignertys/reddit-insights-go/redditinsights"
)

results, err := client.SemanticSearch("test query", 20)
if err != nil {
    var authErr *redditinsights.AuthenticationError
    var rateErr *redditinsights.RateLimitError
    var validErr *redditinsights.ValidationError
    var apiErr *redditinsights.APIError

    switch {
    case errors.As(err, &authErr):
        fmt.Println("Invalid API key")
    case errors.As(err, &rateErr):
        fmt.Println("Rate limit exceeded")
    case errors.As(err, &validErr):
        fmt.Println("Invalid request:", validErr.Message)
    case errors.As(err, &apiErr):
        fmt.Printf("API error (status %d): %s\n", apiErr.StatusCode, apiErr.Message)
    default:
        fmt.Println("Error:", err)
    }
}
```

## Rate Limits

| Tier | Limit |
|------|-------|
| Free | 100 requests/hour |
| Pro | 10,000 requests/month |
| Enterprise | Unlimited |

## License

MIT License

## Support

For support, please visit https://reddit-insights.com or contact support@reddit-insights.com.

