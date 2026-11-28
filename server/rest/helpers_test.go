package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

var (
	testRequestInvalid        = ProblemCode{Code: "request_invalid", Title: "Invalid request", Status: http.StatusBadRequest}
	testAuthorizationRequired = ProblemCode{Code: "authorization_required", Title: "Authorization required", Status: http.StatusUnauthorized}
)

type syncBuffer struct {
	mutex  sync.Mutex
	buffer bytes.Buffer
}

func (b *syncBuffer) Write(data []byte) (int, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.buffer.Write(data)
}

func (b *syncBuffer) String() string {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.buffer.String()
}

type bodyReadResult struct {
	size int
	err  error
}

func passingCheck(context.Context) error {
	return nil
}

func failingCheck(context.Context) error {
	return errors.New("database down")
}

func newJSONLogger(output io.Writer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(output, nil))
}

func newTestHandler(readiness *Readiness) (http.Handler, *syncBuffer) {
	logs := &syncBuffer{}
	handler := NewHandler(Dependencies{Logger: newJSONLogger(logs), Readiness: readiness})
	return handler, logs
}

func serve(handler http.Handler, request *http.Request) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func decodeProblem(t *testing.T, body io.Reader) ProblemDetails {
	t.Helper()
	var problem ProblemDetails
	if err := json.NewDecoder(body).Decode(&problem); err != nil {
		t.Fatalf("decode problem body: %v", err)
	}
	return problem
}

func decodeLogLines(t *testing.T, logs *syncBuffer) []map[string]any {
	t.Helper()
	text := strings.TrimSpace(logs.String())
	if text == "" {
		return nil
	}
	var lines []map[string]any
	for _, raw := range strings.Split(text, "\n") {
		var line map[string]any
		if err := json.Unmarshal([]byte(raw), &line); err != nil {
			t.Fatalf("decode log line %q: %v", raw, err)
		}
		lines = append(lines, line)
	}
	return lines
}

func closeBody(t *testing.T, body io.Closer) {
	t.Helper()
	if err := body.Close(); err != nil {
		t.Errorf("close response body: %v", err)
	}
}

func newPanicTestServer(t *testing.T, logs *syncBuffer) *httptest.Server {
	t.Helper()
	logger := newJSONLogger(logs)
	routes := http.NewServeMux()
	routes.HandleFunc("GET /panic", func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})
	routes.HandleFunc("GET /cut", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "partial")
		_ = http.NewResponseController(w).Flush()
		panic("boom after output")
	})
	routes.HandleFunc("GET /ok", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	server := httptest.NewServer(withRequestID(withRequestLog(logger, withRecovery(logger, routes))))
	t.Cleanup(server.Close)
	return server
}

func newBodyLimitServer(t *testing.T, handled chan<- bodyReadResult) *httptest.Server {
	t.Helper()
	handler := withBodyLimit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		handled <- bodyReadResult{size: len(data), err: err}
		w.WriteHeader(http.StatusNoContent)
	}))
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}
