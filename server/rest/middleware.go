package rest

import (
	"context"
	"crypto/rand"
	"log/slog"
	"net/http"
	"runtime/debug"
	"slices"
	"strings"
	"time"
)

const (
	requestIDHeader     = "X-Request-Id"
	maxRequestBodyBytes = 64 << 10
	bodyTooLargeDetail  = "request body is larger than 64 KiB"
	unmatchedRoute      = "unmatched"
	otherMethod         = "OTHER"
)

var standardMethods = []string{
	http.MethodGet,
	http.MethodHead,
	http.MethodPost,
	http.MethodPut,
	http.MethodPatch,
	http.MethodDelete,
	http.MethodOptions,
}

type requestIDKey struct{}

type requestTraceKey struct{}

type requestTrace struct {
	route   string
	started time.Time
}

type responseRecorder struct {
	http.ResponseWriter
	status  int
	bytes   int
	started bool
}

func (rec *responseRecorder) WriteHeader(status int) {
	if rec.started {
		return
	}
	rec.started = true
	rec.status = status
	rec.ResponseWriter.WriteHeader(status)
}

func (rec *responseRecorder) Write(data []byte) (int, error) {
	if !rec.started {
		rec.WriteHeader(http.StatusOK)
	}
	written, err := rec.ResponseWriter.Write(data)
	rec.bytes += written
	return written, err
}

func (rec *responseRecorder) Unwrap() http.ResponseWriter {
	return rec.ResponseWriter
}

func requestIDFrom(ctx context.Context) string {
	requestID, _ := ctx.Value(requestIDKey{}).(string)
	return requestID
}

func withProblemFallback(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, pattern := mux.Handler(r)
		if pattern != "" {
			recordRoute(r.Context(), pattern)
			mux.ServeHTTP(w, r)
			return
		}
		writeUnroutable(w, r, mux)
	})
}

func recordRoute(ctx context.Context, pattern string) {
	if trace, ok := ctx.Value(requestTraceKey{}).(*requestTrace); ok {
		trace.route = pattern
	}
}

func writeUnroutable(w http.ResponseWriter, r *http.Request, mux *http.ServeMux) {
	requestID := requestIDFrom(r.Context())
	allowed := allowedMethods(mux, r)
	if len(allowed) == 0 {
		WriteProblem(w, requestID, newAppError(NotFound, "no route matches the request path"))
		return
	}
	w.Header().Set("Allow", strings.Join(allowed, ", "))
	WriteProblem(w, requestID, newAppError(MethodNotAllowed, "method is not allowed for this path"))
}

func allowedMethods(mux *http.ServeMux, r *http.Request) []string {
	var allowed []string
	for _, method := range standardMethods {
		probe := r.Clone(r.Context())
		probe.Method = method
		if _, pattern := mux.Handler(probe); pattern != "" {
			allowed = append(allowed, method)
		}
	}
	return allowed
}

func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := rand.Text()
		w.Header().Set(requestIDHeader, requestID)
		ctx := context.WithValue(r.Context(), requestIDKey{}, requestID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func withRequestLog(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		trace := &requestTrace{route: unmatchedRoute, started: time.Now()}
		recorder := &responseRecorder{ResponseWriter: w}
		defer trace.writeLine(logger, r, recorder)
		ctx := context.WithValue(r.Context(), requestTraceKey{}, trace)
		next.ServeHTTP(recorder, r.WithContext(ctx))
	})
}

func (trace *requestTrace) writeLine(logger *slog.Logger, r *http.Request, recorder *responseRecorder) {
	logger.Info("request",
		"request_id", requestIDFrom(r.Context()),
		"method", loggedMethod(r.Method),
		"route", trace.route,
		"status", recorder.status,
		"bytes", recorder.bytes,
		"duration_ms", time.Since(trace.started).Milliseconds(),
	)
}

func loggedMethod(method string) string {
	if slices.Contains(standardMethods, method) {
		return method
	}
	return otherMethod
}

func withRecovery(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recorder := &responseRecorder{ResponseWriter: w}
		defer recoverPanic(logger, recorder, r)
		next.ServeHTTP(recorder, r)
	})
}

func recoverPanic(logger *slog.Logger, recorder *responseRecorder, r *http.Request) {
	recovered := recover()
	if recovered == nil {
		return
	}
	if recovered == http.ErrAbortHandler {
		panic(recovered)
	}
	requestID := requestIDFrom(r.Context())
	logger.Error("handler panicked", "request_id", requestID, "panic", recovered, "stack", string(debug.Stack()))
	if recorder.started {
		panic(http.ErrAbortHandler)
	}
	WriteProblem(recorder, requestID, newAppError(InternalError, internalErrorDetail))
}

func withBodyLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maxRequestBodyBytes {
			WriteProblem(w, requestIDFrom(r.Context()), newAppError(PayloadTooLarge, bodyTooLargeDetail))
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
		next.ServeHTTP(w, r)
	})
}
