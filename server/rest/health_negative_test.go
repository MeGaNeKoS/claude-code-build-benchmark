package rest

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReadyzRefusesRequests(t *testing.T) {
	draining := NewReadiness(passingCheck)
	draining.StartDraining()
	rows := []struct {
		name      string
		readiness *Readiness
	}{
		{name: "check fails", readiness: NewReadiness(failingCheck)},
		{name: "draining with passing check", readiness: draining},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			handler, _ := newTestHandler(row.readiness)

			recorder := serve(handler, httptest.NewRequest(http.MethodGet, "/readyz", nil))

			if recorder.Code != http.StatusServiceUnavailable {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
			}
			if contentType := recorder.Header().Get("Content-Type"); contentType != problemContentType {
				t.Fatalf("Content-Type = %q, want %q", contentType, problemContentType)
			}
			if problem := decodeProblem(t, recorder.Body); problem.Code != "not_ready" {
				t.Fatalf("code = %q, want not_ready", problem.Code)
			}
		})
	}
}
