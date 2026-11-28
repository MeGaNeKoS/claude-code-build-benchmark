package rest

import (
	"net/http"
	"testing"
	"time"
)

const (
	testFailureLimit    = 5
	testWrongPassword   = "wrong password value"
	testLockRetryAfter  = "600"
	testBeforeLockEnds  = 5 * time.Minute
	testAfterLockWindow = 11 * time.Minute
)

func TestSignInRefusesEveryBadCredentialTheSameWay(t *testing.T) {
	rig := newAccountsRig(t)
	mustSignUp(t, rig.handler, testEmail, testPassword)
	rows := []struct {
		name     string
		email    string
		password string
	}{
		{name: "wrong password", email: testEmail, password: testWrongPassword},
		{name: "unknown email", email: "nobody@example.com", password: testPassword},
		{name: "malformed email", email: "not-an-email", password: testPassword},
	}
	var details []string
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			recorder := postJSON(rig.handler, testSignInPath, credentialsBody(t, row.email, row.password))

			if recorder.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
			}
			if challenge := recorder.Header().Get("WWW-Authenticate"); challenge != "Bearer" {
				t.Fatalf("WWW-Authenticate = %q, want Bearer", challenge)
			}
			problem := decodeProblem(t, recorder.Body)
			if problem.Code != "invalid_credentials" {
				t.Fatalf("code = %q, want invalid_credentials", problem.Code)
			}
			details = append(details, problem.Detail)
		})
	}
	for _, detail := range details {
		if detail != details[0] {
			t.Fatalf("details %q differ, want all equal", details)
		}
	}
}

func TestSignInLockAnswers429UntilTheWindowPasses(t *testing.T) {
	rig := newAccountsRig(t)
	mustSignUp(t, rig.handler, testEmail, testPassword)
	for range testFailureLimit {
		if recorder := postJSON(rig.handler, testSignInPath, credentialsBody(t, testEmail, testWrongPassword)); recorder.Code != http.StatusUnauthorized {
			t.Fatalf("failing sign in status = %d, want %d", recorder.Code, http.StatusUnauthorized)
		}
	}
	rig.clock.advance(testBeforeLockEnds)

	locked := postJSON(rig.handler, testSignInPath, credentialsBody(t, testEmail, testPassword))

	if locked.Code != http.StatusTooManyRequests {
		t.Fatalf("locked status = %d, want %d", locked.Code, http.StatusTooManyRequests)
	}
	if retryAfter := locked.Header().Get("Retry-After"); retryAfter != testLockRetryAfter {
		t.Fatalf("Retry-After = %q, want %q", retryAfter, testLockRetryAfter)
	}
	if problem := decodeProblem(t, locked.Body); problem.Code != "sign_in_locked" {
		t.Fatalf("code = %q, want sign_in_locked", problem.Code)
	}
	rig.clock.advance(testAfterLockWindow)

	mustSignIn(t, rig.handler, testEmail, testPassword)
}
