package service_test

import (
	"net/http"
	"testing"

	"roombooking/tests/harness"
)

func TestHealthAndReadinessAnswerOKWithOpenDatabase(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	rows := []struct {
		name string
		path string
	}{
		{name: "liveness", path: "/healthz"},
		{name: "readiness", path: "/readyz"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			response := instance.Do(t, harness.Request{Method: http.MethodGet, Path: row.path})
			if response.Status != http.StatusOK {
				t.Errorf("status %d, want 200: %s", response.Status, response.Body)
			}
		})
	}
}
