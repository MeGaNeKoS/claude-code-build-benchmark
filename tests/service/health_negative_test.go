package service_test

import (
	"net/http"
	"testing"

	"roombooking/tests/harness"
)

func TestReadinessAnswersNotReadyOnceDatabaseIsClosed(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	if err := instance.Program.Close(); err != nil {
		t.Fatalf("close program database: %v", err)
	}
	response := instance.Do(t, harness.Request{Method: http.MethodGet, Path: "/readyz"})
	response.RequireProblem(t, http.StatusServiceUnavailable, "not_ready")
}
