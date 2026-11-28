package rest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealthzAnswersOK(t *testing.T) {
	handler, _ := newTestHandler(NewReadiness(passingCheck))

	recorder := serve(handler, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if body := recorder.Body.String(); body != `{"status":"ok"}` {
		t.Fatalf("body = %s, want %s", body, `{"status":"ok"}`)
	}
}

func TestReadyzAnswersReadyWhenCheckPasses(t *testing.T) {
	handler, _ := newTestHandler(NewReadiness(passingCheck))

	recorder := serve(handler, httptest.NewRequest(http.MethodGet, "/readyz", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if body := recorder.Body.String(); body != `{"status":"ready"}` {
		t.Fatalf("body = %s, want %s", body, `{"status":"ready"}`)
	}
	if contentType := recorder.Header().Get("Content-Type"); contentType != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", contentType)
	}
}

func TestReadyzCheckGetsTwoSecondDeadline(t *testing.T) {
	var deadline time.Time
	var hasDeadline bool
	check := func(ctx context.Context) error {
		deadline, hasDeadline = ctx.Deadline()
		return nil
	}
	handler, _ := newTestHandler(NewReadiness(check))

	serve(handler, httptest.NewRequest(http.MethodGet, "/readyz", nil))

	if !hasDeadline {
		t.Fatal("readiness check context has no deadline")
	}
	remaining := time.Until(deadline)
	if remaining > readinessTimeout || remaining < readinessTimeout-time.Second {
		t.Fatalf("deadline in %v, want about %v", remaining, readinessTimeout)
	}
}
