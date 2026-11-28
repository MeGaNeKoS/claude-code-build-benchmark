package rest

import (
	"log/slog"
	"net/http"
)

type Dependencies struct {
	Logger    *slog.Logger
	Readiness *Readiness
}

func NewHandler(deps Dependencies) http.Handler {
	mux := http.NewServeMux()
	registerHealthRoutes(mux, deps.Readiness)
	routed := withProblemFallback(mux)
	return withRequestID(withRequestLog(deps.Logger, withRecovery(deps.Logger, withBodyLimit(routed))))
}
