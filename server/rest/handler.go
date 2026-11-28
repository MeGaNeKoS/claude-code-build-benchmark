package rest

import (
	"log/slog"
	"net/http"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

type Dependencies struct {
	Logger    *slog.Logger
	Readiness *Readiness
	Location  *time.Location
	Accounts  *accounts.Service
	Booking   *booking.Service
}

type apiHandler func(w http.ResponseWriter, r *http.Request) error

func (h apiHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := h(w, r); err != nil {
		WriteProblem(w, requestIDFrom(r.Context()), err)
	}
}

func NewHandler(deps Dependencies) http.Handler {
	mux := http.NewServeMux()
	registerHealthRoutes(mux, deps.Readiness)
	registerAccountRoutes(mux, deps)
	registerRoomRoutes(mux, deps)
	registerBookingRoutes(mux, deps)
	registerWaitlistRoutes(mux, deps)
	registerExportRoutes(mux, deps)
	routed := withProblemFallback(mux)
	return withRequestID(withRequestLog(deps.Logger, withRecovery(deps.Logger, withBodyLimit(routed))))
}
