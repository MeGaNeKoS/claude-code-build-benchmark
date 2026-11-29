package rest

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

const readinessTimeout = 2 * time.Second

type statusBody struct {
	Status string `json:"status"`
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeStatusBody(w, r, http.StatusOK, statusBody{Status: "ok"})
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
		writeStatusBody(w, r, http.StatusOK, statusBody{Status: "ready"})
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

func writeStatusBody(w http.ResponseWriter, r *http.Request, status int, body statusBody) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("status response not written", "request_id", requestIDFrom(r.Context()), "error", err)
	}
}
