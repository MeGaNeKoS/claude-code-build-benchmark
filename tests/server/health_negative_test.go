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
	notReadyType           = "urn:roombooking:problem:not-ready"
	requestIDHexLength     = 32
)

type problemBody struct {
	Type      string   `json:"type"`
	Title     string   `json:"title"`
	Status    int      `json:"status"`
	Detail    string   `json:"detail"`
	Instance  string   `json:"instance"`
	Code      string   `json:"code"`
	RequestID string   `json:"request_id"`
	Errors    []string `json:"errors"`
}

func TestReadinessAnswersNotReadyAfterClose(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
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
	if problem.Type != notReadyType {
		t.Errorf("problem type = %q, want %q", problem.Type, notReadyType)
	}
	if problem.Title == "" || problem.Detail == "" {
		t.Errorf("problem body misses title or detail: %s", got.body)
	}
	if problem.Status != http.StatusServiceUnavailable {
		t.Errorf("problem status = %d, want %d", problem.Status, http.StatusServiceUnavailable)
	}
	if problem.Code != notReadyCode {
		t.Errorf("problem code = %q, want %q", problem.Code, notReadyCode)
	}
	if problem.Instance != "/problems/"+problem.RequestID {
		t.Errorf("problem instance = %q, want /problems/%s", problem.Instance, problem.RequestID)
	}
	if len(problem.RequestID) != requestIDHexLength || got.requestID != problem.RequestID {
		t.Errorf("problem request_id = %q, header X-Request-ID = %q, want the same %d hex characters",
			problem.RequestID, got.requestID, requestIDHexLength)
	}
	if problem.Errors == nil || len(problem.Errors) != 0 {
		t.Errorf("problem errors = %v, want an empty array", problem.Errors)
	}
}
