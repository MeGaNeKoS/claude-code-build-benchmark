package service_test

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"testing"

	"roombooking/tests/harness"
)

const randomTokenBytes = 32

func randomToken(t *testing.T) string {
	t.Helper()
	raw := make([]byte, randomTokenBytes)
	if _, err := rand.Read(raw); err != nil {
		t.Fatalf("random token: %v", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw)
}

func TestProtectedRouteRefusesMissingOrInvalidToken(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	rows := []struct {
		name          string
		authorization string
	}{
		{name: "no Authorization header", authorization: ""},
		{name: "Basic scheme", authorization: "Basic x"},
		{name: "Bearer without a token", authorization: "Bearer"},
		{name: "unknown 43 character token", authorization: harness.Bearer(randomToken(t))},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			response := instance.Do(t, harness.Request{Method: http.MethodGet, Path: "/me/bookings", Authorization: row.authorization})
			response.RequireProblem(t, http.StatusUnauthorized, "unauthenticated")
			if got := response.Header.Get("WWW-Authenticate"); got != "Bearer" {
				t.Errorf("WWW-Authenticate %q, want %q", got, "Bearer")
			}
		})
	}
}
