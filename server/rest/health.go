package rest

import (
	"context"
	"log/slog"
	"net/http"
)

const (
	jsonContentType       = "application/json"
	notReadyDetail        = "the database does not answer"
	notShuttingDownDetail = "the server is shutting down"
	livenessStatusValue   = "ok"
	readinessStatusValue  = "ready"
)

type Pinger interface {
	PingContext(ctx context.Context) error
}

type statusBody struct {
	Status string `json:"status"`
}

type healthHandler struct {
	database     Pinger
	logger       *slog.Logger
	shuttingDown func() bool
}

func (h healthHandler) serveLiveness(w http.ResponseWriter, r *http.Request) {
	h.respond(w, r, http.StatusOK, statusBody{Status: livenessStatusValue})
}

func (h healthHandler) serveReadiness(w http.ResponseWriter, r *http.Request) {
	if h.shuttingDown() {
		writeProblem(w, r, h.logger, newProblem(notReady, notShuttingDownDetail))
		return
	}
	if err := h.database.PingContext(r.Context()); err != nil {
		h.logger.WarnContext(r.Context(), "readiness ping failed", "error", err)
		writeProblem(w, r, h.logger, newProblem(notReady, notReadyDetail))
		return
	}
	h.respond(w, r, http.StatusOK, statusBody{Status: readinessStatusValue})
}

func (h healthHandler) respond(w http.ResponseWriter, r *http.Request, status int, body any) {
	if err := writeJSON(w, status, jsonContentType, body); err != nil {
		h.logger.ErrorContext(r.Context(), "write response failed", "error", err)
	}
}
