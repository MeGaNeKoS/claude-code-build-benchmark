package service_test

import (
	"net/http"
	"testing"

	"roombooking/tests/harness"
)

func TestRefusedRoutesAnswerProblemBodies(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	rows := []struct {
		name      string
		method    string
		path      string
		status    int
		code      string
		allowHead string
	}{
		{name: "unknown route", method: http.MethodGet, path: "/nowhere", status: http.StatusNotFound, code: "route_not_found"},
		{name: "wrong method", method: http.MethodPatch, path: "/rooms", status: http.StatusMethodNotAllowed, code: "method_not_allowed", allowHead: "GET, HEAD, POST"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			response := instance.Do(t, harness.Request{Method: row.method, Path: row.path})
			response.RequireProblem(t, row.status, row.code)
			if got := response.Header.Get("Allow"); got != row.allowHead {
				t.Errorf("Allow %q, want %q", got, row.allowHead)
			}
		})
	}
}
