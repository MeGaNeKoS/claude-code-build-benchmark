package rest

import (
	"context"
	"log/slog"
	"net/http"
)

const (
	jsonContentType      = "application/json"
	notReadyCode         = "not_ready"
	notReadyDetail       = "the database does not answer"
	notReadyTitle        = "Not ready"
	livenessStatusValue  = "ok"
	readinessStatusValue = "ready"
)

type Pinger interface {
	PingContext(ctx context.Context) error
}

type statusBody struct {
	Status string `json:"status"`
}

type healthHandler struct {
	database Pinger
	logger   *slog.Logger
}

func (h healthHandler) serveLiveness(w http.ResponseWriter, r *http.Request) {
	h.respond(w, r, http.StatusOK, statusBody{Status: livenessStatusValue})
}

func (h healthHandler) serveReadiness(w http.ResponseWriter, r *http.Request) {
	if err := h.database.PingContext(r.Context()); err != nil {
		h.logger.WarnContext(r.Context(), "readiness ping failed", "error", err)
		h.respondProblem(w, r, problem{
			Type:   problemTypeAboutBlank,
			Title:  notReadyTitle,
			Status: http.StatusServiceUnavailable,
			Detail: notReadyDetail,
			Code:   notReadyCode,
		})
		return
	}
	h.respond(w, r, http.StatusOK, statusBody{Status: readinessStatusValue})
}

func (h healthHandler) respond(w http.ResponseWriter, r *http.Request, status int, body any) {
	if err := writeJSON(w, status, jsonContentType, body); err != nil {
		h.logger.ErrorContext(r.Context(), "write response failed", "error", err)
	}
}

func (h healthHandler) respondProblem(w http.ResponseWriter, r *http.Request, p problem) {
	if err := writeProblem(w, p); err != nil {
		h.logger.ErrorContext(r.Context(), "write problem response failed", "error", err)
	}
}
