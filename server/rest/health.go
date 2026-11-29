package rest

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

const readinessTimeout = 2 * time.Second

type statusBody struct {
	Status string `json:"status"`
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, r, http.StatusOK, statusBody{Status: "ok"})
}

func handleReady(probe ReadinessProbe, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), readinessTimeout)
		defer cancel()
		if err := checkReady(ctx, probe); err != nil {
			logger.Error("readiness check failed", "request_id", requestIDFrom(r.Context()), "error", err)
			WriteProblem(w, r, NewAppError(NotReady, "database is not ready"))
			return
		}
		writeJSON(w, r, http.StatusOK, statusBody{Status: "ready"})
	}
}

func checkReady(ctx context.Context, probe ReadinessProbe) error {
	pingResult := make(chan error, 1)
	go func() {
		pingResult <- probe.PingContext(ctx)
	}()
	select {
	case err := <-pingResult:
		if err != nil {
			return err
		}
		return ctx.Err()
	case <-ctx.Done():
		return ctx.Err()
	}
}
