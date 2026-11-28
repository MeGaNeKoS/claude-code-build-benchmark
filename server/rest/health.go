package rest

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"
)

const readinessTimeout = 2 * time.Second

var errDraining = errors.New("server is draining")

type ReadinessCheck func(ctx context.Context) error

type Readiness struct {
	check    ReadinessCheck
	draining atomic.Bool
}

type statusBody struct {
	Status string `json:"status"`
}

func NewReadiness(check ReadinessCheck) *Readiness {
	return &Readiness{check: check}
}

func (r *Readiness) StartDraining() {
	r.draining.Store(true)
}

func (r *Readiness) ready(ctx context.Context) error {
	if r.draining.Load() {
		return errDraining
	}
	checkCtx, cancel := context.WithTimeout(ctx, readinessTimeout)
	defer cancel()
	return r.check(checkCtx)
}

func registerHealthRoutes(mux *http.ServeMux, readiness *Readiness) {
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeStatus(w, http.StatusOK, "ok")
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := readiness.ready(r.Context()); err != nil {
			slog.Default().Warn("readiness refused", "error", err)
			WriteProblem(w, requestIDFrom(r.Context()), newAppError(NotReady, "service is not ready"))
			return
		}
		writeStatus(w, http.StatusOK, "ready")
	})
}

func writeStatus(w http.ResponseWriter, code int, status string) {
	body, err := json.Marshal(statusBody{Status: status})
	if err != nil {
		panic(err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = w.Write(body)
}
