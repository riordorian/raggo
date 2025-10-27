package explainresult

import "context"

type UseCaseInterface interface {
	ExplainResult(ctx context.Context, query string, resultID string, resultContent string) (string, error)
}

type UseCase struct {
	// TODO: add dependencies (LLM client, etc)
}

func New() UseCaseInterface {
	return &UseCase{}
}

func (uc *UseCase) ExplainResult(ctx context.Context, query string, resultID string, resultContent string) (string, error) {
	// TODO: implement LLM-based result explanation
	// Generate an explanation of why this result is relevant to the query
	return "", nil
}
