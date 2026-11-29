package rest

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

type syncBuffer struct {
	mu     sync.Mutex
	buffer strings.Builder
}

func (b *syncBuffer) Write(data []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Write(data)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.String()
}

const (
	panickingPath = "/panic"
	healthyPath   = "/healthy"
	panicValue    = "boom in handler"
	partialBody   = "partial"
)

func TestRecoveryAnswersPanicsAndServesNextRequest(t *testing.T) {
	logs := &syncBuffer{}
	logger := slog.New(slog.NewJSONHandler(logs, nil))
	server := httptest.NewServer(withRequestID(logger, rand.Reader, withRecovery(logger, panicOrWriteOK())))
	t.Cleanup(server.Close)

	panicked := sendGet(t, server.URL+panickingPath)
	if panicked.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", panicked.StatusCode, http.StatusInternalServerError)
	}
	var problem struct {
		Code      string `json:"code"`
		Detail    string `json:"detail"`
		RequestID string `json:"request_id"`
	}
	if err := json.Unmarshal(panicked.Body, &problem); err != nil {
		t.Fatalf("decode problem body %s: %v", panicked.Body, err)
	}
	if problem.Code != internalError.code {
		t.Errorf("problem code = %q, want %q", problem.Code, internalError.code)
	}
	if strings.Contains(string(panicked.Body), panicValue) {
		t.Errorf("problem body leaks the panic value: %s", panicked.Body)
	}
	logLine := decodeLogLine(t, logs.String())
	if logLine["level"] != "ERROR" || logLine["panic"] != panicValue {
		t.Errorf("panic log line = %v, want level ERROR with the panic value", logLine)
	}
	if logLine["request_id"] != problem.RequestID || problem.RequestID == "" {
		t.Errorf("log request_id = %v, body request_id = %q, want the same non-empty id", logLine["request_id"], problem.RequestID)
	}

	next := sendGet(t, server.URL+healthyPath)
	if next.StatusCode != http.StatusOK {
		t.Errorf("next request status = %d, want %d", next.StatusCode, http.StatusOK)
	}
}

func TestRecoveryCutsResponseStartedBeforePanic(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	server := httptest.NewServer(withRecovery(logger, panicAfterWritingStatus()))
	t.Cleanup(server.Close)

	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL+panickingPath, nil)
	if err != nil {
		t.Fatalf("build GET %s: %v", panickingPath, err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("GET %s: %v", panickingPath, err)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusOK)
	}
	if _, err := io.ReadAll(response.Body); err == nil {
		t.Errorf("reading the body of a cut response succeeded, want the connection to be aborted")
	}
}

func panicOrWriteOK() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == panickingPath {
			panic(panicValue)
		}
		w.WriteHeader(http.StatusOK)
	})
}

func panicAfterWritingStatus() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(partialBody)); err != nil {
			panic(err)
		}
		w.(http.Flusher).Flush()
		panic(panicValue)
	})
}

func sendGet(t *testing.T, url string) recordedResponse {
	t.Helper()
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("build GET %s: %v", url, err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read body of GET %s: %v", url, err)
	}
	return recordedResponse{StatusCode: response.StatusCode, Body: body}
}

type recordedResponse struct {
	StatusCode int
	Body       []byte
}

func decodeLogLine(t *testing.T, logs string) map[string]any {
	t.Helper()
	var line map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(logs)), &line); err != nil {
		t.Fatalf("decode log line %q: %v", logs, err)
	}
	return line
}
