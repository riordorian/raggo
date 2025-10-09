package http

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	appexecutor "boilerplate/internal/application/executor/execute"
	"boilerplate/internal/domain/executor"
)

type RouterInterface interface {
	http.Handler
}

type Router struct {
	*chi.Mux
}

func New(r *chi.Mux, uc appexecutor.UseCaseInterface, log *zap.Logger) RouterInterface {
	api := &Router{Mux: r}

	r.Post("/execute", func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			SQL       string `json:"sql"`
			HMAC      string `json:"hmac"`
			Timestamp int64  `json:"timestamp"`
		}

		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			log.Error("failed to decode request", zap.Error(err))
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		executorRequest := &executor.ExecuteRequest{
			SQL:       request.SQL,
			HMAC:      request.HMAC,
			Timestamp: request.Timestamp,
		}

		response, err := uc.Execute(executorRequest)
		if err != nil {
			log.Error("failed to execute SQL", zap.Error(err))
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
	})

	return api
}
