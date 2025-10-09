package execute

import "boilerplate/internal/domain/executor"

type UseCaseInterface interface {
	Execute(request *executor.ExecuteRequest) (*executor.ExecuteResponse, error)
}

type UseCase struct {
	repo      executor.ExecutorRepositoryInterface
	secretKey string
}

