package rest

import (
	"net/http"
	"strings"
	"testing"
)

func TestRecoveryAnswersPanicBeforeOutputAndServesNextRequest(t *testing.T) {
	logs := &syncBuffer{}
	server := newPanicTestServer(t, logs)

	panicked, err := http.Get(server.URL + "/panic")
	if err != nil {
		t.Fatalf("GET /panic: %v", err)
	}
	defer closeBody(t, panicked.Body)
	if panicked.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", panicked.StatusCode, http.StatusInternalServerError)
	}
	if problem := decodeProblem(t, panicked.Body); problem.Code != "internal_error" {
		t.Fatalf("code = %q, want internal_error", problem.Code)
	}

	var panicLine map[string]any
	for _, line := range decodeLogLines(t, logs) {
		if line["level"] == "ERROR" {
			panicLine = line
		}
	}
	if panicLine == nil {
		t.Fatalf("no error line logged: %s", logs.String())
	}
	if panicLine["panic"] != "boom" {
		t.Fatalf("panic = %v, want boom", panicLine["panic"])
	}
	if stack, _ := panicLine["stack"].(string); !strings.Contains(stack, "goroutine") {
		t.Fatalf("stack missing from log line: %v", panicLine)
	}

	normal, err := http.Get(server.URL + "/ok")
	if err != nil {
		t.Fatalf("GET /ok: %v", err)
	}
	defer closeBody(t, normal.Body)
	if normal.StatusCode != http.StatusOK {
		t.Fatalf("next request status = %d, want %d", normal.StatusCode, http.StatusOK)
	}
}
