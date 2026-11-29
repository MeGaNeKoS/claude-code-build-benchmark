package rest

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"roombooking/services/accounts"
)

const (
	healthPath        = "/healthz"
	readyPath         = "/readyz"
	unmatchedPattern  = "/"
	getAllowHeader    = "GET, HEAD"
	postAllowHeader   = "POST"
	deleteAllowHeader = "DELETE"
)

type ReadinessProbe interface {
	PingContext(ctx context.Context) error
}

type Dependencies struct {
	Logger    *slog.Logger
	Readiness ReadinessProbe
	Now       func() time.Time
	Location  *time.Location
	Accounts  *accounts.Service
}

func NewHandler(deps Dependencies) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+healthPath, handleHealth)
	mux.HandleFunc("GET "+readyPath, handleReady(deps.Readiness, deps.Logger))
	mux.HandleFunc("POST "+accountsPath, handleSignUp(deps.Accounts))
	mux.HandleFunc("POST "+sessionsPath, handleSignIn(deps.Accounts, deps.Location))
	mux.HandleFunc("DELETE "+currentSessionPath, authenticated(deps.Accounts, handleSignOut(deps.Accounts)))
	mux.HandleFunc(unmatchedPattern, handleUnmatched)
	return assignRequestID(logRequest(deps.Logger, deps.Now)(recoverPanic(deps.Logger)(limitBody(mux))))
}

func handleUnmatched(w http.ResponseWriter, r *http.Request) {
	allow, pathExists := allowedMethods(r.URL.Path)
	if !pathExists {
		WriteProblem(w, r, NewAppError(RouteNotFound, "no route matches this path"))
		return
	}
	w.Header().Set("Allow", allow)
	WriteProblem(w, r, NewAppError(MethodNotAllowed, "this method is not served on this path"))
}

func allowedMethods(path string) (string, bool) {
	switch path {
	case healthPath, readyPath:
		return getAllowHeader, true
	case accountsPath, sessionsPath:
		return postAllowHeader, true
	case currentSessionPath:
		return deleteAllowHeader, true
	}
	return "", false
}
