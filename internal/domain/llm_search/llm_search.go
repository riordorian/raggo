package llm_search

import "context"

// LLMSearchRequest represents an LLM-powered search query
type LLMSearchRequest struct {
	Query        string                 `json:"query"`
	TopK         int                    `json:"top_k"`
	MaxResults   int                    `json:"max_results,omitempty"`
	UseReranking bool                   `json:"use_reranking,omitempty"`
	Filters      map[string]interface{} `json:"filters,omitempty"`
	Context      string                 `json:"context,omitempty"`
}

// LLMSearchResult represents a single LLM-powered search result
type LLMSearchResult struct {
	ID          string                 `json:"id"`
	Content     string                 `json:"content"`
	Relevance   float64                `json:"relevance"`
	Explanation string                 `json:"explanation,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// LLMSearchResponse represents the LLM-powered search results
type LLMSearchResponse struct {
	Results     []*LLMSearchResult `json:"results"`
	Count       int                `json:"count"`
	Query       string             `json:"query"`
	LLMQuery    string             `json:"llm_query,omitempty"`
	Explanation string             `json:"explanation,omitempty"`
}

// LLMClientInterface defines the interface for LLM operations
type LLMClientInterface interface {
	GenerateEmbedding(ctx context.Context, text string) ([]float64, error)
	RerankResults(ctx context.Context, query string, results []*LLMSearchResult) ([]*LLMSearchResult, error)
	RewriteQuery(ctx context.Context, query string, context string) (string, error)
	GenerateExplanation(ctx context.Context, query string, result *LLMSearchResult) (string, error)
}

// LLMSearchRepositoryInterface defines the interface for LLM search operations
type LLMSearchRepositoryInterface interface {
	SearchWithEmbedding(ctx context.Context, embedding []float64, topK int, filters map[string]interface{}) ([]*LLMSearchResult, error)
	GetDocument(ctx context.Context, id string) (*LLMSearchResult, error)
}

// LLMSearchServiceInterface defines the interface for LLM search service operations
type LLMSearchServiceInterface interface {
	Search(ctx context.Context, request *LLMSearchRequest) (*LLMSearchResponse, error)
	SearchWithReranking(ctx context.Context, request *LLMSearchRequest) (*LLMSearchResponse, error)
	ExplainResult(ctx context.Context, query string, result *LLMSearchResult) (string, error)
}
