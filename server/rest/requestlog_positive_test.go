package rest

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestLogWritesOneInfoLinePerRequest(t *testing.T) {
	handler, logs := newTestHandler(NewReadiness(passingCheck))

	recorder := serve(handler, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	lines := decodeLogLines(t, logs)
	if len(lines) != 1 {
		t.Fatalf("log lines = %d, want 1: %s", len(lines), logs.String())
	}
	line := lines[0]
	if line["level"] != "INFO" {
		t.Fatalf("level = %v, want INFO", line["level"])
	}
	if line["request_id"] != recorder.Header().Get(requestIDHeader) {
		t.Fatalf("request_id = %v, header = %q", line["request_id"], recorder.Header().Get(requestIDHeader))
	}
	if line["method"] != http.MethodGet || line["route"] != "GET /healthz" {
		t.Fatalf("method = %v, route = %v", line["method"], line["route"])
	}
	if line["status"] != float64(http.StatusOK) {
		t.Fatalf("status = %v, want %d", line["status"], http.StatusOK)
	}
	if line["bytes"] != float64(len(`{"status":"ok"}`)) {
		t.Fatalf("bytes = %v", line["bytes"])
	}
	if _, present := line["duration_ms"]; !present {
		t.Fatalf("duration_ms missing: %v", line)
	}
}
