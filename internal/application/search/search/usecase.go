package search

import "context"

type UseCaseInterface interface {
	Search(ctx context.Context, query string, topK int, filters map[string]interface{}) (*SearchResponse, error)
}

type SearchResponse struct {
	Results []SearchResult
	Count   int
	Query   string
}

type SearchResult struct {
	ID       string
	Content  string
	Score    float64
	Metadata map[string]interface{}
}

type UseCase struct {
	// TODO: add dependencies (repo, etc)
}

func New() UseCaseInterface {
	return &UseCase{}
}

func (uc *UseCase) Search(ctx context.Context, query string, topK int, filters map[string]interface{}) (*SearchResponse, error) {
	// TODO: implement search logic
	return &SearchResponse{
		Results: []SearchResult{},
		Count:   0,
		Query:   query,
	}, nil
}
