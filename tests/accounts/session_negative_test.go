package accounts_test

import (
	"net/http"
	"reflect"
	"testing"

	"roombooking/tests/harness"
)

const invalidCredentialsCode = "invalid_credentials"

func TestSignInRefusesWrongPasswordAndUnknownEmailAlike(t *testing.T) {
	instance := signedUpInstance(t)
	rows := []struct {
		name     string
		email    string
		password string
	}{
		{name: "wrong password for an existing account", email: anaEmail, password: "wrong-password!"},
		{name: "email with no account", email: "nobody@example.com", password: anaPassword},
	}
	var problems []harness.Problem
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			problem := signInRequest(t, instance, row.email, row.password).RequireProblem(t, http.StatusUnauthorized, invalidCredentialsCode)
			problems = append(problems, problem)
		})
	}
	if len(problems) != len(rows) {
		t.Fatalf("got %d refusals, want %d", len(problems), len(rows))
	}
	first, second := problems[0], problems[1]
	if first.Title != second.Title || first.Detail != second.Detail || !reflect.DeepEqual(first.Errors, second.Errors) {
		t.Errorf("refusals differ: %+v and %+v", first, second)
	}
}

func TestSignedOutTokenIsRefusedAndSecondSignOutIsRefused(t *testing.T) {
	instance := signedUpInstance(t)
	token := signInRequest(t, instance, anaEmail, anaPassword).RequireStatus(t, http.StatusCreated).Token(t)
	instance.Do(t, harness.Request{Method: http.MethodDelete, Path: currentSessionPath, Authorization: harness.Bearer(token)}).RequireStatus(t, http.StatusNoContent)
	listBookingsWith(t, instance, token).RequireProblem(t, http.StatusUnauthorized, "unauthenticated")
	instance.Do(t, harness.Request{Method: http.MethodDelete, Path: currentSessionPath, Authorization: harness.Bearer(token)}).RequireProblem(t, http.StatusUnauthorized, "unauthenticated")
}

func TestSessionIsRefusedAtExactExpiry(t *testing.T) {
	instance := signedUpInstance(t)
	token := signInRequest(t, instance, anaEmail, anaPassword).RequireStatus(t, http.StatusCreated).Token(t)
	instance.Clock.Advance(sessionLifetime)
	listBookingsWith(t, instance, token).RequireProblem(t, http.StatusUnauthorized, "unauthenticated")
}
