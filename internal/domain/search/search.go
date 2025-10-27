package search

import "context"

// SearchRequest represents a search query
type SearchRequest struct {
	Query   string                 `json:"query"`
	TopK    int                    `json:"top_k"`
	Filters map[string]interface{} `json:"filters,omitempty"`
}

// SearchResult represents a single search result
type SearchResult struct {
	ID       string                 `json:"id"`
	Content  string                 `json:"content"`
	Score    float64                `json:"score"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// SearchResponse represents the search results
type SearchResponse struct {
	Results []*SearchResult `json:"results"`
	Count   int             `json:"count"`
	Query   string          `json:"query"`
}

// SearchRepositoryInterface defines the interface for search operations
type SearchRepositoryInterface interface {
	Search(ctx context.Context, query string, topK int, filters map[string]interface{}) ([]*SearchResult, error)
	SimilaritySearch(ctx context.Context, queryVector []float64, topK int, filters map[string]interface{}) ([]*SearchResult, error)
}

// SearchServiceInterface defines the interface for search service operations
type SearchServiceInterface interface {
	Search(ctx context.Context, request *SearchRequest) (*SearchResponse, error)
	HybridSearch(ctx context.Context, request *SearchRequest) (*SearchResponse, error)
}
