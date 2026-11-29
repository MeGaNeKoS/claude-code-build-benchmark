package rest

import (
	"log/slog"
	"net/http"
)

type Dependencies struct {
	Readiness Pinger
	Logger    *slog.Logger
}

func NewHandler(deps Dependencies) http.Handler {
	health := healthHandler{database: deps.Readiness, logger: deps.Logger}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", health.serveLiveness)
	mux.HandleFunc("GET /readyz", health.serveReadiness)
	return mux
}
