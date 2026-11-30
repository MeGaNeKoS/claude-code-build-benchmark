package service_test

import (
	"net/http"
	"testing"

	"roombooking/tests/harness"
)

const (
	memberEmail    = "member@example.test"
	memberPassword = "correct-horse-battery-staple"
	secretQuery    = "/me/bookings?secret=q"
)

type memberRequests struct {
	instance *harness.Instance
	signIn   harness.Response
	list     harness.Response
	token    string
}

func signInThenListBookings(t *testing.T) memberRequests {
	t.Helper()
	instance := harness.Start(t, harness.Options{})
	instance.SignUp(t, memberEmail, memberPassword)
	instance.Logs.Reset()
	signIn := instance.Do(t, harness.Request{
		Method: http.MethodPost,
		Path:   "/sessions",
		Body:   harness.JSONBody(t, map[string]string{"email": memberEmail, "password": memberPassword}),
	})
	if signIn.Status != http.StatusCreated {
		t.Fatalf("sign in: status %d, want 201: %s", signIn.Status, signIn.Body)
	}
	token := signIn.Token(t)
	list := instance.Do(t, harness.Request{
		Method:        http.MethodGet,
		Path:          secretQuery,
		Authorization: harness.Bearer(token),
	})
	return memberRequests{instance: instance, signIn: signIn, list: list, token: token}
}

func TestEachRequestWritesOneRequestLine(t *testing.T) {
	requests := signInThenListBookings(t)
	entries := requests.instance.Logs.Entries(t)
	if len(entries) != 2 {
		t.Fatalf("log lines %d, want 2 request lines: %v", len(entries), entries)
	}
	rows := []struct {
		name     string
		response harness.Response
		method   string
		route    string
	}{
		{name: "sign in", response: requests.signIn, method: http.MethodPost, route: "POST /sessions"},
		{name: "list bookings", response: requests.list, method: http.MethodGet, route: "GET /me/bookings"},
	}
	for index, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			entry := entries[index]
			if entry["msg"] != "request" {
				t.Errorf("msg %v, want request", entry["msg"])
			}
			if entry["request_id"] != row.response.RequestID() {
				t.Errorf("request_id %v, want X-Request-Id %q", entry["request_id"], row.response.RequestID())
			}
			if entry["method"] != row.method {
				t.Errorf("method %v, want %s", entry["method"], row.method)
			}
			if entry["route"] != row.route {
				t.Errorf("route %v, want %s", entry["route"], row.route)
			}
			if entry["status"] != float64(row.response.Status) {
				t.Errorf("status %v, want %d", entry["status"], row.response.Status)
			}
			if entry["bytes"] != float64(len(row.response.Body)) {
				t.Errorf("bytes %v, want %d", entry["bytes"], len(row.response.Body))
			}
			if _, ok := entry["duration_ms"].(float64); !ok {
				t.Errorf("duration_ms %v, want a number", entry["duration_ms"])
			}
			if remote, _ := entry["remote_addr"].(string); remote == "" {
				t.Errorf("remote_addr is empty")
			}
		})
	}
}
