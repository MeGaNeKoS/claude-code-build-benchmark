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
	requestIDHeader     = "X-Request-Id"
	maxBodyBytes        = 16 << 10
	maxLoggedFieldBytes = 256
)

type requestIDKey struct{}

type loggerKey struct{}

func assignRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := rand.Text()
		w.Header().Set(requestIDHeader, requestID)
		ctx := context.WithValue(r.Context(), requestIDKey{}, requestID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func requestIDFrom(ctx context.Context) string {
	requestID, _ := ctx.Value(requestIDKey{}).(string)
	return requestID
}

func loggerFrom(ctx context.Context) *slog.Logger {
	logger, ok := ctx.Value(loggerKey{}).(*slog.Logger)
	if !ok {
		return slog.Default()
	}
	return logger
}

func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recorder := &responseRecorder{ResponseWriter: w}
		started := time.Now()
		ctx := context.WithValue(r.Context(), loggerKey{}, logger)
		defer func() {
			logger.Info("request",
				"request_id", requestIDFrom(r.Context()),
				"method", boundedForLog(r.Method),
				"path", boundedForLog(r.URL.EscapedPath()),
				"status", recorder.statusCode(),
				"duration_ms", time.Since(started).Milliseconds(),
				"bytes", recorder.bytes,
			)
		}()
		next.ServeHTTP(recorder, r.WithContext(ctx))
	})
}

func boundedForLog(value string) string {
	if len(value) > maxLoggedFieldBytes {
		return value[:maxLoggedFieldBytes]
	}
	return value
}

func recoverPanics(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recorder := &responseRecorder{ResponseWriter: w}
		defer func() {
			if recovered := recover(); recovered != nil {
				respondToPanic(logger, recorder, r)
			}
		}()
		next.ServeHTTP(recorder, r)
	})
}

func respondToPanic(logger *slog.Logger, recorder *responseRecorder, r *http.Request) {
	logger.Error("handler panicked",
		"request_id", requestIDFrom(r.Context()),
		"stack", string(debug.Stack()),
	)
	if recorder.wroteHeader() {
		panic(http.ErrAbortHandler)
	}
	WriteProblem(recorder, r, NewAppError(ProblemCodeInternalError, internalErrorDetail))
}

func limitBodies(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maxBodyBytes {
			WriteProblem(w, r, NewAppError(ProblemCodePayloadTooLarge, "The request body is larger than 16 KiB."))
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		next.ServeHTTP(w, r)
	})
}

type responseRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (r *responseRecorder) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}
	r.ResponseWriter.WriteHeader(status)
}

func (r *responseRecorder) Write(body []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	written, err := r.ResponseWriter.Write(body)
	r.bytes += written
	return written, err
}

func (r *responseRecorder) wroteHeader() bool {
	return r.status != 0
}

func (r *responseRecorder) statusCode() int {
	if r.status == 0 {
		return http.StatusOK
	}
	return r.status
}
