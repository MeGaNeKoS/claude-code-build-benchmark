package rest

import (
	"context"
	"encoding/hex"
	"io"
	"log/slog"
	"net/http"
	"time"
	"unicode/utf8"
)

const (
	requestIDBytes       = 16
	requestIDHeader      = "X-Request-ID"
	maxBodyBytes         = 64 * 1024
	maxLoggedTextBytes   = 200
	requestLogMessage    = "request"
	connectionHeader     = "Connection"
	connectionCloseValue = "close"
)

type requestIDKey struct{}

func withRequestID(logger *slog.Logger, random io.Reader, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := make([]byte, requestIDBytes)
		if _, err := io.ReadFull(random, raw); err != nil {
			writeProblem(w, r, logger, err)
			return
		}
		requestID := hex.EncodeToString(raw)
		w.Header().Set(requestIDHeader, requestID)
		ctx := context.WithValue(r.Context(), requestIDKey{}, requestID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func withRequestLog(logger *slog.Logger, now func() time.Time, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		entry := requestLogEntry{logger: logger, now: now, started: now(), request: r}
		tracked := trackResponse(w)
		defer entry.write(r.Context(), tracked)
		next.ServeHTTP(tracked, r)
	})
}

type requestLogEntry struct {
	logger  *slog.Logger
	now     func() time.Time
	started time.Time
	request *http.Request
}

func (e requestLogEntry) write(ctx context.Context, tracked *responseTracker) {
	e.logger.InfoContext(ctx, requestLogMessage,
		"request_id", requestIDFrom(ctx),
		"method", e.request.Method,
		"path", truncateForLog(e.request.URL.Path),
		"status", tracked.status,
		"duration_ms", e.now().Sub(e.started).Milliseconds(),
		"bytes", tracked.bytesWritten,
	)
}

func withRecovery(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tracked := trackResponse(w)
		guard := panicGuard{logger: logger, request: r, tracked: tracked}
		defer guard.recoverPanic(r.Context())
		next.ServeHTTP(tracked, r)
	})
}

type panicGuard struct {
	logger  *slog.Logger
	request *http.Request
	tracked *responseTracker
}

func (g panicGuard) recoverPanic(ctx context.Context) {
	recovered := recover()
	if recovered == nil {
		return
	}
	g.logger.ErrorContext(ctx, "panic recovered", "request_id", requestIDFrom(ctx), "panic", recovered)
	if g.tracked.wroteHeader {
		panic(http.ErrAbortHandler)
	}
	writeProblem(g.tracked, g.request, g.logger, newProblem(internalError, internalErrorDetail))
}

func withBodyLimit(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maxBodyBytes {
			w.Header().Set(connectionHeader, connectionCloseValue)
			writeProblem(w, r, logger, payloadTooLargeProblem())
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		next.ServeHTTP(w, r)
	})
}

func truncateForLog(text string) string {
	if len(text) <= maxLoggedTextBytes {
		return text
	}
	cut := maxLoggedTextBytes
	for !utf8.RuneStart(text[cut]) {
		cut--
	}
	return text[:cut]
}

type responseTracker struct {
	http.ResponseWriter
	status       int
	bytesWritten int64
	wroteHeader  bool
}

func trackResponse(w http.ResponseWriter) *responseTracker {
	return &responseTracker{ResponseWriter: w, status: http.StatusOK}
}

func (t *responseTracker) WriteHeader(status int) {
	if !t.wroteHeader {
		t.status = status
		t.wroteHeader = true
	}
	t.ResponseWriter.WriteHeader(status)
}

func (t *responseTracker) Write(data []byte) (int, error) {
	t.wroteHeader = true
	n, err := t.ResponseWriter.Write(data)
	t.bytesWritten += int64(n)
	return n, err
}

func (t *responseTracker) Flush() {
	t.wroteHeader = true
	if flusher, ok := t.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (t *responseTracker) Unwrap() http.ResponseWriter {
	return t.ResponseWriter
}
