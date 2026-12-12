package rest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path"
	"sort"
	"strings"
	"time"

	"room-booking/services/accounts"
	"room-booking/services/reservations"
)

const (
	maxBodyBytes   = 64 << 10
	requestTimeout = 15 * time.Second
)

type Dependencies struct {
	Accounts     *accounts.Service
	Reservations *reservations.Service
	Ready        func(context.Context) error
	Log          *slog.Logger
	Now          func() time.Time
	RequestID    func() string
}

type Server struct {
	accounts     *accounts.Service
	reservations *reservations.Service
	mux          *http.ServeMux
	ready        func(context.Context) error
	log          *slog.Logger
	now          func() time.Time
	requestID    func() string
}

type endpoint func(http.ResponseWriter, *http.Request) error

func New(deps Dependencies) *Server {
	server := &Server{mux: http.NewServeMux(), accounts: deps.Accounts, reservations: deps.Reservations, ready: deps.Ready, log: deps.Log, now: deps.Now, requestID: deps.RequestID}
	server.register("/v1/signup", map[string]endpoint{http.MethodPost: server.signup})
	server.register("/v1/signin", map[string]endpoint{http.MethodPost: server.signin})
	server.register("/v1/signout", map[string]endpoint{http.MethodPost: server.signedIn(server.signout)})
	server.registerRooms()
	server.registerBookings()
	server.registerWaitlist()
	server.register("/v1/exports/bookings.csv", map[string]endpoint{http.MethodGet: server.signedIn(server.exportBookings)})
	server.register("/healthz", map[string]endpoint{http.MethodGet: server.live})
	server.register("/readyz", map[string]endpoint{http.MethodGet: server.readiness})
	return server
}

func (s *Server) register(pattern string, methods map[string]endpoint) {
	allowed := make([]string, 0, len(methods))
	for method := range methods {
		allowed = append(allowed, method)
	}
	sort.Strings(allowed)
	allow := strings.Join(allowed, ", ")
	s.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		tracked := w.(*response)
		tracked.route = pattern
		if r.ContentLength > maxBodyBytes {
			w.Header().Set("Connection", "close")
			s.writeProblem(tracked, r, &problem{category: requestTooLarge, detail: "Send a smaller JSON body."})
			return
		}
		action, found := methods[r.Method]
		if !found {
			closeUnreadBody(w, r)
			w.Header().Set("Allow", allow)
			s.writeProblem(tracked, r, &problem{category: methodNotAllowed, detail: "Use a method listed in the Allow header."})
			return
		}
		if err := action(w, r); err != nil {
			if tracked.status != 0 {
				s.log.ErrorContext(r.Context(), "response interrupted", "request_id", tracked.requestID, "cause_type", fmt.Sprintf("%T", err))
				panic(http.ErrAbortHandler)
			}
			s.writeProblem(tracked, r, err)
		}
	})
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := s.now()
	tracked := &response{ResponseWriter: w, requestID: s.requestID(), route: "unmatched"}
	w.Header().Set("X-Request-ID", tracked.requestID)
	if r.URL.Path == "/v1" || strings.HasPrefix(r.URL.Path, "/v1/") {
		w.Header().Set("Cache-Control", "no-store")
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	r = r.WithContext(ctx)
	defer s.finishRequest(tracked, r, start)
	_, pattern := s.mux.Handler(r)
	if pattern == "" || r.URL.Path != path.Clean(r.URL.Path) {
		closeUnreadBody(w, r)
		s.writeProblem(tracked, r, &problem{category: notFound, detail: "Select an existing route or resource."})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	s.mux.ServeHTTP(tracked, r)
}

func closeUnreadBody(w http.ResponseWriter, r *http.Request) {
	if r.ContentLength != 0 {
		w.Header().Set("Connection", "close")
	}
}

func (s *Server) finishRequest(w *response, r *http.Request, start time.Time) {
	failure := recover()
	defer func() {
		s.log.InfoContext(r.Context(), "request", "request_id", w.requestID, "method", logMethod(r.Method),
			"route", w.route, "status", w.status, "duration", s.now().Sub(start))
	}()
	if failure == nil {
		return
	}
	if failure != http.ErrAbortHandler {
		s.log.ErrorContext(r.Context(), "request panicked", "request_id", w.requestID, "cause_type", fmt.Sprintf("%T", failure))
		if w.status == 0 {
			s.writeProblem(w, r, &problem{category: internalError, detail: "Refer to the request ID when reporting this failure."})
			return
		}
	}
	panic(http.ErrAbortHandler)
}

func logMethod(method string) string {
	switch method {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodHead,
		http.MethodOptions, http.MethodConnect, http.MethodPatch, http.MethodTrace:
		return method
	default:
		return "other"
	}
}

func (s *Server) live(w http.ResponseWriter, r *http.Request) error {
	if err := rejectBody(w, r); err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, struct {
		Status string `json:"status"`
	}{"live"})
}

func (s *Server) readiness(w http.ResponseWriter, r *http.Request) error {
	if err := rejectBody(w, r); err != nil {
		return err
	}
	if err := s.ready(r.Context()); err != nil {
		return &problem{category: notReady, detail: "Wait for the service and its database to become available."}
	}
	return writeJSON(w, http.StatusOK, struct {
		Status string `json:"status"`
	}{"ready"})
}

func rejectBody(w http.ResponseWriter, r *http.Request) error {
	var firstByte [1]byte
	n, err := io.ReadFull(r.Body, firstByte[:])
	if n == 0 && errors.Is(err, io.EOF) {
		return nil
	}
	w.Header().Set("Connection", "close")
	return &problem{category: requestInvalid, detail: "Send this request without a body."}
}

func writeJSON(w http.ResponseWriter, status int, body any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(body)
}

type response struct {
	http.ResponseWriter
	requestID string
	route     string
	status    int
}

func (w *response) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *response) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(p)
}

func (w *response) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
