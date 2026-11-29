package server

import (
	"net/http"
	"testing"

	"roombooking/tests/testapp"
)

const (
	healthzBody = `{"status":"ok"}`
	readyzBody  = `{"status":"ready"}`
)

func TestHealthRoutesAnswerWhileRunning(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})

	cases := []struct {
		path string
		body string
	}{
		{path: "/healthz", body: healthzBody},
		{path: "/readyz", body: readyzBody},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			t.Parallel()
			got := get(t, program.Server.URL+tc.path)

			if got.status != http.StatusOK {
				t.Fatalf("status = %d, want %d", got.status, http.StatusOK)
			}
			if string(got.body) != tc.body {
				t.Errorf("body = %s, want %s", got.body, tc.body)
			}
		})
	}
}
