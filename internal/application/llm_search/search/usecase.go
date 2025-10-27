package search

import "context"

type UseCaseInterface interface {
	Search(ctx context.Context, query string, topK int, useReranking bool, filters map[string]interface{}) (*LLMSearchResponse, error)
}

type LLMSearchResponse struct {
	Results     []LLMSearchResult
	Count       int
	Query       string
	LLMQuery    string
	Explanation string
}

type LLMSearchResult struct {
	ID          string
	Content     string
	Relevance   float64
	Explanation string
	Metadata    map[string]interface{}
}

type UseCase struct {
	// TODO: add dependencies (LLM client, vector search, etc)
}

func New() UseCaseInterface {
	return &UseCase{}
}

func (uc *UseCase) Search(ctx context.Context, query string, topK int, useReranking bool, filters map[string]interface{}) (*LLMSearchResponse, error) {
	// TODO: implement LLM-powered search logic
	// Steps:
	// 1. Query rewriting with LLM
	// 2. Generate embeddings
	// 3. Vector search
	// 4. Optional: reranking with LLM
	// 5. Generate explanations

	return &LLMSearchResponse{
		Results: []LLMSearchResult{},
		Count:   0,
		Query:   query,
	}, nil
}
