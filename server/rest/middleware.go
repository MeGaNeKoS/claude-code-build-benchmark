package rest

import (
	"context"
	"crypto/rand"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"
)

const (
	requestIDHeader      = "X-Request-Id"
	maxRequestBodyBytes  = 64 << 10
	unmatchedRouteLabel  = "unmatched"
	nonStandardMethodTag = "OTHER"
)

var standardMethods = map[string]bool{
	http.MethodGet:     true,
	http.MethodHead:    true,
	http.MethodPost:    true,
	http.MethodPut:     true,
	http.MethodPatch:   true,
	http.MethodDelete:  true,
	http.MethodConnect: true,
	http.MethodOptions: true,
	http.MethodTrace:   true,
}

type requestIDKey struct{}

func requestIDFrom(ctx context.Context) string {
	requestID, _ := ctx.Value(requestIDKey{}).(string)
	return requestID
}

type responseRecorder struct {
	http.ResponseWriter
	status      int
	bytes       int
	wroteHeader bool
}

func (rec *responseRecorder) WriteHeader(status int) {
	if !rec.wroteHeader {
		rec.status = status
		rec.wroteHeader = true
	}
	rec.ResponseWriter.WriteHeader(status)
}

func (rec *responseRecorder) Write(body []byte) (int, error) {
	if !rec.wroteHeader {
		rec.WriteHeader(http.StatusOK)
	}
	written, err := rec.ResponseWriter.Write(body)
	rec.bytes += written
	return written, err
}

func assignRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := rand.Text()
		w.Header().Set(requestIDHeader, requestID)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey{}, requestID)))
	})
}

func logRequest(logger *slog.Logger, now func() time.Time) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			recorder := &responseRecorder{ResponseWriter: w}
			started := now()
			defer func() {
				logger.Info("request",
					"request_id", requestIDFrom(r.Context()),
					"method", loggedMethod(r.Method),
					"route", routeLabel(r.Pattern),
					"status", recorder.status,
					"duration_ms", now().Sub(started).Milliseconds(),
					"bytes", recorder.bytes,
					"remote_addr", r.RemoteAddr,
				)
			}()
			next.ServeHTTP(recorder, r)
		})
	}
}

func loggedMethod(method string) string {
	if standardMethods[method] {
		return method
	}
	return nonStandardMethodTag
}

func routeLabel(pattern string) string {
	if pattern == "" || pattern == unmatchedPattern {
		return unmatchedRouteLabel
	}
	return pattern
}

func recoverPanic(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			recorder := &responseRecorder{ResponseWriter: w}
			defer func() {
				panicValue := recover()
				if panicValue == nil {
					return
				}
				if panicValue == http.ErrAbortHandler {
					panic(http.ErrAbortHandler)
				}
				logger.Error("handler panicked",
					"request_id", requestIDFrom(r.Context()),
					"panic", panicValue,
					"stack", string(debug.Stack()),
				)
				if recorder.wroteHeader {
					panic(http.ErrAbortHandler)
				}
				WriteProblem(recorder, r, NewAppError(InternalError, "internal server error"))
			}()
			next.ServeHTTP(recorder, r)
		})
	}
}

func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maxRequestBodyBytes {
			WriteProblem(w, r, NewAppError(RequestTooLarge, "request body is over 64 KiB"))
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
		next.ServeHTTP(w, r)
	})
}
