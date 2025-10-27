package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	appexecutor "rag/internal/application/executor/execute"
	"rag/internal/domain/executor"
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
			SQL string `json:"sql"`
		}

		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			log.Error("failed to decode request", zap.Error(err))
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		timestamp, err := strconv.ParseInt(r.Header.Get("X-Timestamp"), 10, 64)
		if err != nil {
			log.Error("failed to parse timestamp", zap.Error(err))
			http.Error(w, "Invalid timestamp", http.StatusBadRequest)
			return
		}

		executorRequest := &executor.ExecuteRequest{
			SQL:       request.SQL,
			HMAC:      r.Header.Get("X-Signature"),
			Timestamp: timestamp,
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
