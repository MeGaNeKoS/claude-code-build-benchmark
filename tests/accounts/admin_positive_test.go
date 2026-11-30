package accounts_test

import (
	"net/http"
	"testing"

	"roombooking/tests/harness"
)

const replacementAdminPassword = "replacement-password-2"

var weekdays = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

func openRoomBody(t *testing.T) string {
	t.Helper()
	hours := make(map[string]map[string]int, len(weekdays))
	for _, day := range weekdays {
		hours[day] = map[string]int{"open": 0, "close": 24}
	}
	return harness.JSONBody(t, map[string]any{"name": "Alpha", "capacity": 5, "opening_hours": hours})
}

func createRoomWith(t *testing.T, instance *harness.Instance, token string) harness.Response {
	t.Helper()
	return instance.Do(t, harness.Request{Method: http.MethodPost, Path: "/rooms", Authorization: harness.Bearer(token), Body: openRoomBody(t)})
}

func TestConfiguredAdminSignsInAndCreatesRoom(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	token := instance.AdminToken(t)
	createRoomWith(t, instance, token).RequireStatus(t, http.StatusCreated)
}

func TestAdminPasswordKeptAcrossRestart(t *testing.T) {
	first := harness.Start(t, harness.Options{})
	if err := first.Program.Close(); err != nil {
		t.Fatalf("close first program: %v", err)
	}
	second := harness.Start(t, harness.Options{DBPath: first.DBPath, AdminPassword: replacementAdminPassword})
	second.SignIn(t, harness.AdminEmail, harness.AdminPassword)
}
