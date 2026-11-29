package rest

import (
	"log/slog"
	"net/http"
	"time"

	accountsservice "roombooking/services/accounts"
	schedulingservice "roombooking/services/scheduling"
)

type Dependencies struct {
	Logger     *slog.Logger
	Readiness  ReadinessChecker
	Accounts   *accountsservice.Service
	Scheduling *schedulingservice.Service
	Location   *time.Location
}

func NewHandler(deps Dependencies) http.Handler {
	routes := http.NewServeMux()
	routes.HandleFunc("GET /healthz", handleHealth)
	routes.HandleFunc("GET /readyz", readinessHandler(deps.Readiness))
	routes.HandleFunc("POST /accounts", signUpHandler(deps.Accounts))
	routes.HandleFunc("POST /sessions", signInHandler(deps.Accounts))
	routes.Handle("DELETE /sessions/current", requireSignedIn(deps.Accounts, signOutHandler(deps.Accounts)))
	routes.Handle("POST /rooms", requireSignedIn(deps.Accounts, requireAdmin(createRoomHandler(deps.Scheduling))))
	routes.Handle("PUT /rooms/{room_id}", requireSignedIn(deps.Accounts, requireAdmin(updateRoomHandler(deps.Scheduling))))
	routes.Handle("DELETE /rooms/{room_id}", requireSignedIn(deps.Accounts, requireAdmin(deleteRoomHandler(deps.Scheduling))))
	routes.Handle("GET /rooms", requireSignedIn(deps.Accounts, listRoomsHandler(deps.Scheduling)))
	routes.Handle("GET /rooms/{room_id}", requireSignedIn(deps.Accounts, getRoomHandler(deps.Scheduling)))
	routes.Handle("GET /rooms/{room_id}/slots", requireSignedIn(deps.Accounts, dayViewHandler(deps.Scheduling, deps.Location)))
	routes.Handle("POST /bookings", requireSignedIn(deps.Accounts, bookHandler(deps.Scheduling, deps.Location)))
	routes.Handle("POST /bookings/{booking_id}/cancel", requireSignedIn(deps.Accounts, cancelHandler(deps.Scheduling, deps.Location)))
	routes.Handle("POST /bookings/{booking_id}/reschedule", requireSignedIn(deps.Accounts, rescheduleHandler(deps.Scheduling, deps.Location)))
	routes.Handle("POST /waitlist-entries", requireSignedIn(deps.Accounts, joinWaitlistHandler(deps.Scheduling, deps.Location)))
	routes.Handle("GET /me/waitlist-entries", requireSignedIn(deps.Accounts, myWaitlistEntriesHandler(deps.Scheduling, deps.Location)))
	routes.Handle("GET /me/bookings", requireSignedIn(deps.Accounts, myBookingsHandler(deps.Scheduling, deps.Location)))
	routes.Handle("GET /admin/bookings.csv", requireSignedIn(deps.Accounts, requireAdmin(exportBookingsHandler(deps.Scheduling, deps.Location))))
	return assignRequestID(logRequests(deps.Logger, recoverPanics(deps.Logger, limitBodies(routeOrRefuse(routes)))))
}

func routeOrRefuse(routes *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, pattern := routes.Handler(r); pattern != "" {
			routes.ServeHTTP(w, r)
			return
		}
		refuseUnroutedRequest(w, r, routes)
	})
}

func refuseUnroutedRequest(w http.ResponseWriter, r *http.Request, routes *http.ServeMux) {
	fallback := &headerProbe{header: make(http.Header)}
	routes.ServeHTTP(fallback, r)
	allowedMethods := fallback.header.Get("Allow")
	if allowedMethods == "" {
		WriteProblem(w, r, NewAppError(ProblemCodeNotFound, "No route matches this path."))
		return
	}
	w.Header().Set("Allow", allowedMethods)
	WriteProblem(w, r, NewAppError(ProblemCodeMethodNotAllowed, "This route does not accept this method."))
}

type headerProbe struct {
	header http.Header
}

func (p *headerProbe) Header() http.Header {
	return p.header
}

func (p *headerProbe) Write(body []byte) (int, error) {
	return len(body), nil
}

func (p *headerProbe) WriteHeader(int) {}
