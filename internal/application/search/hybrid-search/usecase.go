package hybridsearch

import "context"

type UseCaseInterface interface {
	HybridSearch(ctx context.Context, query string, topK int, filters map[string]interface{}) (*HybridSearchResponse, error)
}

type HybridSearchResponse struct {
	Results []HybridSearchResult
	Count   int
	Query   string
}

type HybridSearchResult struct {
	ID          string
	Content     string
	BM25Score   float64
	VectorScore float64
	FinalScore  float64
	Metadata    map[string]interface{}
}

type UseCase struct {
	// TODO: add dependencies (vector search, BM25 search, etc)
}

func New() UseCaseInterface {
	return &UseCase{}
}

func (uc *UseCase) HybridSearch(ctx context.Context, query string, topK int, filters map[string]interface{}) (*HybridSearchResponse, error) {
	// TODO: implement hybrid search logic (combine vector and keyword search)
	return &HybridSearchResponse{
		Results: []HybridSearchResult{},
		Count:   0,
		Query:   query,
	}, nil
}
