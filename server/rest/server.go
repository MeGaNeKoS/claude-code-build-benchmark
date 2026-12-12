package rest

import (
	"context"
	"crypto/rand"
	"log/slog"
	"maps"
	"net/http"
	"room-booking/services/accounts"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

type Server struct {
	identity *accounts.Service
	mux      *http.ServeMux
	now      func() time.Time
	ready    func(context.Context) error
	draining atomic.Bool
}

type endpoint func(http.ResponseWriter, *http.Request) error
type methods map[string]endpoint

func New(ready func(context.Context) error, now func() time.Time) *Server {
	s := &Server{mux: http.NewServeMux(), ready: ready, now: now}
	s.route("/health", methods{"GET": health})
	s.route("/ready", methods{"GET": s.readiness})
	s.route("/", methods{})
	return s
}

func (s *Server) Drain() { s.draining.Store(true) }

func health(w http.ResponseWriter, _ *http.Request) error {
	return send(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) readiness(w http.ResponseWriter, r *http.Request) error {
	if s.draining.Load() {
		return unavailable()
	}
	if err := s.ready(r.Context()); err != nil {
		return err
	}
	return health(w, r)
}

func (s *Server) route(pattern string, routes methods) {
	allowed := strings.Join(slices.Sorted(maps.Keys(routes)), ", ")
	s.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		if len(routes) == 0 {
			problem(w, refusal(404, "not_found", "No such endpoint."))
			return
		}
		run, ok := routes[r.Method]
		if !ok {
			w.Header().Set("Allow", allowed)
			problem(w, refusal(405, "method_not_allowed", "Choose a supported method."))
			return
		}
		if err := run(w, r); err != nil {
			problem(w, err)
		}
	})
}

type response struct {
	http.ResponseWriter
	status, size int
}

func (w *response) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *response) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(200)
	}
	n, err := w.ResponseWriter.Write(b)
	w.size += n
	return n, err
}

func (w *response) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (s *Server) ServeHTTP(output http.ResponseWriter, r *http.Request) {
	start := s.now()
	w := &response{ResponseWriter: output}
	id := rand.Text()
	w.Header().Set("X-Request-ID", id)
	w.Header().Set("Cache-Control", "no-store")
	defer func() {
		slog.Info("request", "request_id", id, "method", boundedMethod(r.Method), "route", r.Pattern, "status", w.status, "bytes", w.size, "elapsed_ms", s.now().Sub(start).Milliseconds())
	}()
	defer func() {
		if failure := recover(); failure != nil {
			slog.Error("request aborted", "request_id", id, "panic_type", panicType(failure))
			if w.status != 0 {
				panic(http.ErrAbortHandler)
			}
			problem(w, refusal(500, "internal_error", "The request could not be completed."))
		}
	}()
	if r.ContentLength > maxBody {
		problem(w, tooLarge())
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	s.mux.ServeHTTP(w, r)
}

func boundedMethod(method string) string {
	if len(method) > 32 {
		return "OTHER"
	}
	return method
}
