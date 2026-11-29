package rest

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/scheduling"
)

const (
	healthPath        = "/healthz"
	readyPath         = "/readyz"
	unmatchedPattern  = "/"
	getAllowHeader    = "GET, HEAD"
	postAllowHeader   = "POST"
	deleteAllowHeader = "DELETE"
	roomsAllowHeader  = "GET, HEAD, POST"
	roomAllowHeader   = "GET, HEAD, PUT, DELETE"
)

type ReadinessProbe interface {
	PingContext(ctx context.Context) error
}

type Dependencies struct {
	Logger     *slog.Logger
	Readiness  ReadinessProbe
	Now        func() time.Time
	Location   *time.Location
	Accounts   *accounts.Service
	Scheduling *scheduling.Service
}

func NewHandler(deps Dependencies) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+healthPath, handleHealth)
	mux.HandleFunc("GET "+readyPath, handleReady(deps.Readiness, deps.Logger))
	mux.HandleFunc("POST "+accountsPath, handleSignUp(deps.Accounts))
	mux.HandleFunc("POST "+sessionsPath, handleSignIn(deps.Accounts, deps.Location))
	mux.HandleFunc("DELETE "+currentSessionPath, authenticated(deps.Accounts, handleSignOut(deps.Accounts)))
	mux.HandleFunc("POST "+roomsPath, authenticated(deps.Accounts, handleCreateRoom(deps.Scheduling)))
	mux.HandleFunc("GET "+roomsPath, authenticated(deps.Accounts, handleListRooms(deps.Scheduling)))
	mux.HandleFunc("GET "+roomPathPattern, authenticated(deps.Accounts, handleGetRoom(deps.Scheduling)))
	mux.HandleFunc("PUT "+roomPathPattern, authenticated(deps.Accounts, handleEditRoom(deps.Scheduling, deps.Location)))
	mux.HandleFunc("DELETE "+roomPathPattern, authenticated(deps.Accounts, handleDeleteRoom(deps.Scheduling)))
	mux.HandleFunc("GET "+roomDayPathPattern, authenticated(deps.Accounts, handleDayView(deps.Scheduling, deps.Location)))
	mux.HandleFunc("POST "+bookingsPath, authenticated(deps.Accounts, handleBook(deps.Scheduling, deps.Location)))
	mux.HandleFunc("GET "+myBookingsPath, authenticated(deps.Accounts, handleMyBookings(deps.Scheduling, deps.Location)))
	mux.HandleFunc("POST "+bookingCancelPathPattern, authenticated(deps.Accounts, handleCancel(deps.Scheduling, deps.Location)))
	mux.HandleFunc("POST "+bookingReschedulePathPattern, authenticated(deps.Accounts, handleReschedule(deps.Scheduling, deps.Location)))
	mux.HandleFunc("POST "+waitlistPath, authenticated(deps.Accounts, handleJoinWaitlist(deps.Scheduling, deps.Location)))
	mux.HandleFunc("GET "+myWaitlistPath, authenticated(deps.Accounts, handleMyWaitlist(deps.Scheduling, deps.Location)))
	mux.HandleFunc("GET "+exportBookingsPath, authenticated(deps.Accounts, handleExportBookings(deps.Scheduling, deps.Location, deps.Logger)))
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
	case roomsPath:
		return roomsAllowHeader, true
	case bookingsPath:
		return postAllowHeader, true
	case myBookingsPath, myWaitlistPath:
		return getAllowHeader, true
	case waitlistPath:
		return postAllowHeader, true
	case exportBookingsPath:
		return getAllowHeader, true
	}
	if isRoomPath(path) {
		return roomAllowHeader, true
	}
	if isRoomDayPath(path) {
		return getAllowHeader, true
	}
	if isBookingActionPath(path, bookingCancelSegment) || isBookingActionPath(path, bookingRescheduleSegment) {
		return postAllowHeader, true
	}
	return "", false
}

func isBookingActionPath(path string, action string) bool {
	remainder, found := strings.CutPrefix(path, bookingsPath+"/")
	id, segment, hasSegment := strings.Cut(remainder, "/")
	return found && hasSegment && id != "" && !strings.Contains(id, "/") && segment == action
}

func isRoomPath(path string) bool {
	id, found := strings.CutPrefix(path, roomsPath+"/")
	return found && id != "" && !strings.Contains(id, "/")
}

func isRoomDayPath(path string) bool {
	remainder, found := strings.CutPrefix(path, roomsPath+"/")
	id, day, hasDays := strings.Cut(remainder, "/days/")
	return found && hasDays && id != "" && !strings.Contains(id, "/") && day != "" && !strings.Contains(day, "/")
}
