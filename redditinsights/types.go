package redditinsights

// SearchResult represents a single search result.
type SearchResult struct {
	ID              string  `json:"id"`
	Title           string  `json:"title"`
	Content         string  `json:"content"`
	Subreddit       string  `json:"subreddit"`
	Upvotes         int     `json:"upvotes"`
	Comments        int     `json:"comments"`
	Created         string  `json:"created"`
	Relevance       float64 `json:"relevance,omitempty"`
	SimilarityScore float64 `json:"similarity_score,omitempty"`
	Sentiment       string  `json:"sentiment,omitempty"`
	URL             string  `json:"url"`
}

// SemanticSearchResponse is the response from semantic search.
type SemanticSearchResponse struct {
	Success bool `json:"success"`
	Data    *struct {
		Query            string         `json:"query"`
		Results          []SearchResult `json:"results"`
		Total            int            `json:"total"`
		ProcessingTimeMs int            `json:"processing_time_ms"`
		AISummary        string         `json:"ai_summary,omitempty"`
	} `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

// VectorSearchResponse is the response from vector search.
type VectorSearchResponse struct {
	Success bool `json:"success"`
	Data    *struct {
		Query            string         `json:"query"`
		Results          []SearchResult `json:"results"`
		Total            int            `json:"total"`
		ProcessingTimeMs int            `json:"processing_time_ms"`
	} `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

// TrendTopic represents a trending topic.
type TrendTopic struct {
	ID               string   `json:"id"`
	Topic            string   `json:"topic"`
	PostCount        int      `json:"post_count"`
	TotalUpvotes     int      `json:"total_upvotes"`
	TotalComments    int      `json:"total_comments"`
	AvgSentiment     float64  `json:"avg_sentiment"`
	TopSubreddits    []string `json:"top_subreddits"`
	TrendingKeywords []string `json:"trending_keywords"`
	SamplePosts      []struct {
		ID        string `json:"id"`
		Title     string `json:"title"`
		Subreddit string `json:"subreddit"`
		Upvotes   int    `json:"upvotes"`
		Comments  int    `json:"comments"`
		Created   string `json:"created"`
	} `json:"sample_posts"`
	TrendScore float64 `json:"trend_score"`
	GrowthRate float64 `json:"growth_rate"`
}

// TrendsResponse is the response from trends endpoint.
type TrendsResponse struct {
	Success bool `json:"success"`
	Data    *struct {
		Trends    []TrendTopic `json:"trends"`
		Total     int          `json:"total"`
		DateRange struct {
			Start string `json:"start"`
			End   string `json:"end"`
		} `json:"date_range"`
		ProcessingTimeMs int `json:"processing_time_ms"`
	} `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

// Sonar represents a monitoring sonar.
type Sonar struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Query           string `json:"query"`
	Description     string `json:"description,omitempty"`
	Enabled         bool   `json:"enabled"`
	Schedule        string `json:"schedule"`
	LastExecutedAt  string `json:"lastExecutedAt,omitempty"`
	NextExecutionAt string `json:"nextExecutionAt,omitempty"`
	CreatedAt       string `json:"createdAt"`
}

// SonarsResponse is the response from list sonars endpoint.
type SonarsResponse struct {
	Success bool `json:"success"`
	Data    *struct {
		Sonars []Sonar `json:"sonars"`
	} `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

// CreateSonarResponse is the response from create sonar endpoint.
type CreateSonarResponse struct {
	Success bool `json:"success"`
	Data    *struct {
		Sonar Sonar `json:"sonar"`
	} `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

// SonarExecution represents a sonar execution.
type SonarExecution struct {
	ID               string `json:"id"`
	Status           string `json:"status"`
	ExecutedAt       string `json:"executedAt"`
	NewPostsCount    int    `json:"newPostsCount"`
	Triggered        bool   `json:"triggered"`
	TriggerReason    string `json:"triggerReason,omitempty"`
	NotificationSent bool   `json:"notificationSent"`
	AISummary        string `json:"aiSummary,omitempty"`
}

// ExecutionsResponse is the response from get executions endpoint.
type ExecutionsResponse struct {
	Success bool `json:"success"`
	Data    *struct {
		Executions []SonarExecution `json:"executions"`
		Total      int              `json:"total"`
		Limit      int              `json:"limit"`
		Offset     int              `json:"offset"`
	} `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

// ExecutionDetailResponse is the response from get execution detail endpoint.
type ExecutionDetailResponse struct {
	Success bool `json:"success"`
	Data    *struct {
		Execution struct {
			ID             string   `json:"id"`
			SonarID        string   `json:"sonarId"`
			SonarName      string   `json:"sonarName"`
			Status         string   `json:"status"`
			ExecutedAt     string   `json:"executedAt"`
			Query          string   `json:"query"`
			Keywords       []string `json:"keywords"`
			NewPostsCount  int      `json:"newPostsCount"`
			AISummary      string   `json:"aiSummary,omitempty"`
			Triggered      bool     `json:"triggered"`
			TriggerReason  string   `json:"triggerReason,omitempty"`
			NotificationSent bool   `json:"notificationSent"`
		} `json:"execution"`
		Results []SearchResult `json:"results"`
		Stats   struct {
			TotalPosts    int `json:"totalPosts"`
			AvgUpvotes    float64 `json:"avgUpvotes"`
			AvgComments   float64 `json:"avgComments"`
			TopSubreddits []struct {
				Name  string `json:"name"`
				Count int    `json:"count"`
			} `json:"topSubreddits"`
			SentimentBreakdown struct {
				Positive int `json:"positive"`
				Negative int `json:"negative"`
				Neutral  int `json:"neutral"`
			} `json:"sentimentBreakdown"`
		} `json:"stats"`
	} `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

