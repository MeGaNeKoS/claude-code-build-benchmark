package accounts

import (
	"net/http"
	"testing"
	"time"

	"roombooking/tests/testapp"
)

func TestSignInAcceptsTheCorrectPasswordExactlyWhenTheOldestFailureIsFifteenMinutesOld(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	signUp(t, program.Server.URL, testEmail, testPassword)
	failSignIns(t, program, testEmail, 5, time.Minute)

	program.Clock.Set(program.Clock.Now().Add(11*time.Minute - time.Second))
	justBefore := signIn(t, program.Server.URL, testEmail, testPassword)
	if justBefore.status != http.StatusTooManyRequests {
		t.Fatalf("one second early status = %d, want %d; body %s", justBefore.status, http.StatusTooManyRequests, justBefore.body)
	}

	program.Clock.Set(program.Clock.Now().Add(time.Second))
	atWindowEnd := signIn(t, program.Server.URL, testEmail, testPassword)
	if atWindowEnd.status != http.StatusCreated {
		t.Errorf("at fifteen minutes status = %d, want %d; body %s", atWindowEnd.status, http.StatusCreated, atWindowEnd.body)
	}
}

func TestSignInAcceptsFailuresSpreadSoNoFifteenMinuteWindowHoldsFive(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	signUp(t, program.Server.URL, testEmail, testPassword)
	failSignIns(t, program, testEmail, 5, 4*time.Minute)

	got := signIn(t, program.Server.URL, testEmail, testPassword)

	if got.status != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}
}

func TestSignInClearsTheFailuresOfAnEmailAfterASuccess(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	signUp(t, program.Server.URL, testEmail, testPassword)
	failSignIns(t, program, testEmail, 4, 0)
	if got := signIn(t, program.Server.URL, testEmail, testPassword); got.status != http.StatusCreated {
		t.Fatalf("first correct password status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}
	failSignIns(t, program, testEmail, 4, 0)

	got := signIn(t, program.Server.URL, testEmail, testPassword)

	if got.status != http.StatusCreated {
		t.Fatalf("status = %d, want %d after a success cleared the count; body %s", got.status, http.StatusCreated, got.body)
	}
}

func TestSignInDoesNotLetFailuresForOneEmailBlockAnother(t *testing.T) {
	t.Parallel()
	const otherEmail = "bob@example.com"
	program := testapp.New(t, testapp.Options{})
	signUp(t, program.Server.URL, testEmail, testPassword)
	signUp(t, program.Server.URL, otherEmail, testPassword)
	failSignIns(t, program, testEmail, 5, 0)

	got := signIn(t, program.Server.URL, otherEmail, testPassword)

	if got.status != http.StatusCreated {
		t.Fatalf("status = %d, want %d for the other email; body %s", got.status, http.StatusCreated, got.body)
	}
}

func TestSignInPrunesFailuresOlderThanFifteenMinutesWhenAnotherFailureIsRecorded(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	signUp(t, program.Server.URL, testEmail, testPassword)
	failSignIns(t, program, testEmail, 5, 4*time.Minute)

	failures := storedSignInFailures(t, program.DatabasePath, testEmail)

	if len(failures) != 4 {
		t.Fatalf("stored failures = %d, want 4: the failure fifteen minutes old is pruned", len(failures))
	}
	cutoff := program.Clock.Now().Add(-15 * time.Minute)
	for _, failure := range failures {
		if !failure.After(cutoff) {
			t.Errorf("stored failure at %s is older than fifteen minutes before %s", failure, program.Clock.Now())
		}
	}
}
