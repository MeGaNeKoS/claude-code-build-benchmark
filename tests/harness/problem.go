package harness

import (
	"encoding/json"
	"strings"
	"testing"
)

const (
	problemContentType = "application/problem+json"
	problemTypePrefix  = "urn:roombooking:problem:"
	problemPathPrefix  = "/problems/"
)

type Problem struct {
	Type      string       `json:"type"`
	Title     string       `json:"title"`
	Status    int          `json:"status"`
	Detail    string       `json:"detail"`
	Instance  string       `json:"instance"`
	Code      string       `json:"code"`
	RequestID string       `json:"request_id"`
	Errors    []FieldError `json:"errors"`
}

type FieldError struct {
	Field  string `json:"field"`
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

func (r Response) Token(t *testing.T) string {
	t.Helper()
	var session struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(r.Body, &session); err != nil {
		t.Fatalf("decode session body %q: %v", r.Body, err)
	}
	return session.Token
}

func (r Response) Problem(t *testing.T) Problem {
	t.Helper()
	var problem Problem
	if err := json.Unmarshal(r.Body, &problem); err != nil {
		t.Fatalf("decode problem body %q: %v", r.Body, err)
	}
	return problem
}

func (r Response) RequireProblem(t *testing.T, status int, code string) Problem {
	t.Helper()
	problem := r.requireProblemShape(t, status, code)
	if problem.Errors == nil || len(problem.Errors) != 0 {
		t.Errorf("errors %v, want an empty array", problem.Errors)
	}
	return problem
}

func (r Response) RequireFieldProblem(t *testing.T, status int, code string) Problem {
	t.Helper()
	problem := r.requireProblemShape(t, status, code)
	if len(problem.Errors) == 0 {
		t.Errorf("errors is empty, want field errors")
	}
	return problem
}

func (r Response) requireProblemShape(t *testing.T, status int, code string) Problem {
	t.Helper()
	if r.Status != status {
		t.Fatalf("status %d, want %d: %s", r.Status, status, r.Body)
	}
	if got := r.Header.Get("Content-Type"); got != problemContentType {
		t.Errorf("Content-Type %q, want %q", got, problemContentType)
	}
	problem := r.Problem(t)
	wantType := problemTypePrefix + strings.ReplaceAll(code, "_", "-")
	if problem.Type != wantType {
		t.Errorf("type %q, want %q", problem.Type, wantType)
	}
	if problem.Title == "" || problem.Detail == "" {
		t.Errorf("title %q and detail %q must both be set", problem.Title, problem.Detail)
	}
	if problem.Status != status {
		t.Errorf("body status %d, want %d", problem.Status, status)
	}
	if problem.Code != code {
		t.Errorf("code %q, want %q", problem.Code, code)
	}
	if problem.RequestID != r.RequestID() {
		t.Errorf("request_id %q, want the X-Request-Id %q", problem.RequestID, r.RequestID())
	}
	if want := problemPathPrefix + r.RequestID(); problem.Instance != want {
		t.Errorf("instance %q, want %q", problem.Instance, want)
	}
	return problem
}
