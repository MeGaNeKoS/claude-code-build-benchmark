package server

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"

	"roombooking/tests/testapp"
)

const (
	longPathLength      = 300
	truncatedPathLength = 200
	requestLogMessage   = "request"
)

type lockedBuffer struct {
	mu     sync.Mutex
	buffer bytes.Buffer
}

func (b *lockedBuffer) Write(data []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Write(data)
}

func (b *lockedBuffer) lines() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return strings.Split(strings.TrimSuffix(b.buffer.String(), "\n"), "\n")
}

type requestLine struct {
	Msg        string  `json:"msg"`
	Level      string  `json:"level"`
	RequestID  string  `json:"request_id"`
	Method     string  `json:"method"`
	Path       string  `json:"path"`
	Status     int     `json:"status"`
	DurationMS float64 `json:"duration_ms"`
	Bytes      int64   `json:"bytes"`
}

func TestEveryResponseCarriesDistinctRequestIDs(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})

	first := get(t, program.Server.URL+"/healthz")
	second := get(t, program.Server.URL+"/healthz")

	for _, id := range []string{first.requestID, second.requestID} {
		if len(id) != requestIDHexLength {
			t.Fatalf("X-Request-ID = %q, want %d hex characters", id, requestIDHexLength)
		}
		if _, err := hex.DecodeString(id); err != nil {
			t.Fatalf("X-Request-ID = %q is not hex: %v", id, err)
		}
	}
	if first.requestID == second.requestID {
		t.Errorf("two requests share X-Request-ID %q", first.requestID)
	}
}

func TestEveryRequestWritesOneInfoLogLine(t *testing.T) {
	t.Parallel()
	logs := &lockedBuffer{}
	program := testapp.New(t, testapp.Options{LogWriter: logs})
	longPath := "/" + strings.Repeat("a", longPathLength-1)

	healthy := get(t, program.Server.URL+"/healthz")
	missing := get(t, program.Server.URL+longPath)

	lines := logs.lines()
	if len(lines) != 2 {
		t.Fatalf("log lines = %d, want 2: %v", len(lines), lines)
	}
	okLine := decodeRequestLine(t, lines[0])
	missingLine := decodeRequestLine(t, lines[1])

	if okLine.Msg != requestLogMessage || okLine.Level != "INFO" {
		t.Errorf("first line msg/level = %q/%q, want %q/INFO", okLine.Msg, okLine.Level, requestLogMessage)
	}
	if okLine.RequestID != healthy.requestID || okLine.Method != http.MethodGet || okLine.Path != "/healthz" {
		t.Errorf("first line = %+v, want request id %q, GET /healthz", okLine, healthy.requestID)
	}
	if okLine.Status != http.StatusOK || okLine.Bytes != int64(len(healthy.body)) {
		t.Errorf("first line status/bytes = %d/%d, want %d/%d", okLine.Status, okLine.Bytes, http.StatusOK, len(healthy.body))
	}
	if okLine.DurationMS < 0 {
		t.Errorf("first line duration_ms = %v, want a non-negative duration", okLine.DurationMS)
	}
	if missingLine.RequestID != missing.requestID || missingLine.Method != http.MethodGet {
		t.Errorf("second line = %+v, want request id %q, GET", missingLine, missing.requestID)
	}
	if missingLine.Status != http.StatusNotFound || missingLine.Bytes != int64(len(missing.body)) {
		t.Errorf("second line status/bytes = %d/%d, want %d/%d", missingLine.Status, missingLine.Bytes, http.StatusNotFound, len(missing.body))
	}
	if len(missingLine.Path) != truncatedPathLength || !strings.HasPrefix(longPath, missingLine.Path) {
		t.Errorf("second line path has %d bytes, want the first %d bytes of the request path", len(missingLine.Path), truncatedPathLength)
	}
}

func decodeRequestLine(t *testing.T, line string) requestLine {
	t.Helper()
	var decoded requestLine
	if err := json.Unmarshal([]byte(line), &decoded); err != nil {
		t.Fatalf("decode log line %q: %v", line, err)
	}
	return decoded
}
