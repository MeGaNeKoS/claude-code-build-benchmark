package server

import (
	"encoding/json"
	"net/http"
	"testing"

	"roombooking/tests/testapp"
)

const (
	problemJSONContentType = "application/problem+json"
	notReadyCode           = "not_ready"
)

type problemBody struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail"`
	Code   string `json:"code"`
}

func TestReadinessAnswersNotReadyAfterClose(t *testing.T) {
	program := testapp.New(t)
	if err := program.App.Close(); err != nil {
		t.Fatalf("close program: %v", err)
	}

	got := get(t, program.Server.URL+"/readyz")

	if got.status != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", got.status, http.StatusServiceUnavailable)
	}
	if got.contentType != problemJSONContentType {
		t.Errorf("Content-Type = %q, want %q", got.contentType, problemJSONContentType)
	}
	var problem problemBody
	if err := json.Unmarshal(got.body, &problem); err != nil {
		t.Fatalf("decode problem body %s: %v", got.body, err)
	}
	if problem.Type == "" || problem.Title == "" || problem.Detail == "" {
		t.Errorf("problem body misses type, title, or detail: %s", got.body)
	}
	if problem.Status != http.StatusServiceUnavailable {
		t.Errorf("problem status = %d, want %d", problem.Status, http.StatusServiceUnavailable)
	}
	if problem.Code != notReadyCode {
		t.Errorf("problem code = %q, want %q", problem.Code, notReadyCode)
	}
}
