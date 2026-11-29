package rest

import (
	"context"
	"net/http"
)

type ReadinessChecker interface {
	PingContext(ctx context.Context) error
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func readinessHandler(checker ReadinessChecker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := checker.PingContext(r.Context()); err != nil {
			loggerFrom(r.Context()).Warn("readiness ping failed", "request_id", requestIDFrom(r.Context()), "error", err.Error())
			WriteProblem(w, r, NewAppError(ProblemCodeStorageUnavailable, "The database did not answer a ping."))
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}
