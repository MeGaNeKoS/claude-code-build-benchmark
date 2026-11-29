package rest

import (
	"io"
	"log/slog"
	"net/http"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

type Dependencies struct {
	Readiness    Pinger
	Logger       *slog.Logger
	Random       io.Reader
	Now          func() time.Time
	ShuttingDown func() bool
	Accounts     *accounts.Service
	Rooms        *booking.Service
	Location     *time.Location
}

func NewHandler(deps Dependencies) http.Handler {
	health := healthHandler{database: deps.Readiness, logger: deps.Logger, shuttingDown: deps.ShuttingDown}
	signUps := accountsHandler{service: deps.Accounts, logger: deps.Logger, location: deps.Location}
	rooms := roomsHandler{service: deps.Rooms, logger: deps.Logger}
	bookings := bookingsHandler{service: deps.Rooms, logger: deps.Logger, location: deps.Location}
	waitlist := waitlistHandler{service: deps.Rooms, logger: deps.Logger, location: deps.Location}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", health.serveLiveness)
	mux.HandleFunc("GET /readyz", health.serveReadiness)
	mux.HandleFunc("POST /v1/accounts", signUps.signUp)
	mux.HandleFunc("POST /v1/sessions", signUps.signIn)
	mux.HandleFunc("DELETE /v1/sessions/current", signUps.signedIn(signUps.signOut))
	mux.HandleFunc("GET /v1/me", signUps.signedIn(signUps.me))
	mux.HandleFunc("POST /v1/rooms", signUps.signedIn(rooms.create))
	mux.HandleFunc("GET /v1/rooms", signUps.signedIn(rooms.list))
	mux.HandleFunc("GET /v1/rooms/{roomID}", signUps.signedIn(rooms.get))
	mux.HandleFunc("PUT /v1/rooms/{roomID}", signUps.signedIn(rooms.edit))
	mux.HandleFunc("DELETE /v1/rooms/{roomID}", signUps.signedIn(rooms.remove))
	mux.HandleFunc("POST /v1/bookings", signUps.signedIn(bookings.create))
	mux.HandleFunc("GET /v1/me/bookings", signUps.signedIn(bookings.listOwn))
	mux.HandleFunc("POST /v1/bookings/{bookingID}/cancel", signUps.signedIn(bookings.cancel))
	mux.HandleFunc("POST /v1/bookings/{bookingID}/reschedule", signUps.signedIn(bookings.reschedule))
	mux.HandleFunc("GET /v1/rooms/{roomID}/days/{date}", signUps.signedIn(bookings.dayView))
	mux.HandleFunc("POST /v1/waitlist", signUps.signedIn(waitlist.join))
	mux.HandleFunc("GET /v1/me/waitlist", signUps.signedIn(waitlist.listOwn))
	mux.HandleFunc("GET /v1/admin/bookings.csv", signUps.signedIn(bookings.exportBookings))

	handler := routeOrProblem(mux, deps.Logger)
	handler = withBodyLimit(deps.Logger, handler)
	handler = withRecovery(deps.Logger, handler)
	handler = withRequestLog(deps.Logger, deps.Now, handler)
	return withRequestID(deps.Logger, deps.Random, handler)
}

func routeOrProblem(mux *http.ServeMux, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, pattern := mux.Handler(r); pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}
		writeUnmatched(w, r, logger, mux)
	})
}

func writeUnmatched(w http.ResponseWriter, r *http.Request, logger *slog.Logger, mux *http.ServeMux) {
	fallback, _ := mux.Handler(r)
	probe := &headerProbe{header: make(http.Header)}
	fallback.ServeHTTP(probe, r)
	if allowed := probe.header.Get("Allow"); allowed != "" {
		w.Header().Set("Allow", allowed)
		writeProblem(w, r, logger, newProblem(methodNotAllowed, methodNotAllowedDetail))
		return
	}
	writeProblem(w, r, logger, newProblem(notFound, routeNotFoundDetail))
}

type headerProbe struct {
	header http.Header
}

func (p *headerProbe) Header() http.Header {
	return p.header
}

func (p *headerProbe) Write(data []byte) (int, error) {
	return len(data), nil
}

func (p *headerProbe) WriteHeader(int) {}
