package accounts

import (
	"net/http"
	"reflect"
	"testing"
	"time"

	"roombooking/tests/testapp"
)

func TestSignInRefusesTheCorrectPasswordAfterFiveFailuresInFifteenMinutes(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	signUp(t, program.Server.URL, testEmail, testPassword)
	failSignIns(t, program, testEmail, 5, time.Minute)

	got := signIn(t, program.Server.URL, testEmail, testPassword)

	if got.status != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusTooManyRequests, got.body)
	}
	if code := decodeProblem(t, got).Code; code != throttledCode {
		t.Errorf("code = %q, want %s", code, throttledCode)
	}
	if retry := got.header.Get(retryAfterHeader); retry != retryAfterFromFourMinutes {
		t.Errorf("Retry-After = %q, want %s", retry, retryAfterFromFourMinutes)
	}
}

func TestSignInRefusesAnUnknownEmailTheSameWayAsARegisteredOne(t *testing.T) {
	t.Parallel()
	const unknownEmail = "zed@example.com"
	program := testapp.New(t, testapp.Options{})
	signUp(t, program.Server.URL, testEmail, testPassword)
	var registeredBody map[string]any

	for _, email := range []string{testEmail, unknownEmail} {
		failSignIns(t, program, email, 5, 0)

		got := signIn(t, program.Server.URL, email, wrongPassword)

		if got.status != http.StatusTooManyRequests {
			t.Fatalf("sixth attempt status = %d, want %d; body %s", got.status, http.StatusTooManyRequests, got.body)
		}
		body := withoutPerRequestMembers(t, got.body)
		if registeredBody == nil {
			registeredBody = body
			continue
		}
		if !reflect.DeepEqual(body, registeredBody) {
			t.Errorf("body = %v, want the registered email's body %v", body, registeredBody)
		}
	}
}

func TestSignInRefusesWithoutCountingItsOwnAttempt(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	signUp(t, program.Server.URL, testEmail, testPassword)
	failSignIns(t, program, testEmail, 5, 0)
	program.Clock.Set(program.Clock.Now().Add(14 * time.Minute))

	refused := signIn(t, program.Server.URL, testEmail, wrongPassword)

	if refused.status != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want %d; body %s", refused.status, http.StatusTooManyRequests, refused.body)
	}
	if rows := storedSignInFailures(t, program.DatabasePath, testEmail); len(rows) != 5 {
		t.Errorf("stored failures = %d, want 5: a refused attempt must not be recorded", len(rows))
	}
	program.Clock.Set(program.Clock.Now().Add(time.Minute))
	if got := signIn(t, program.Server.URL, testEmail, testPassword); got.status != http.StatusCreated {
		t.Errorf("correct password at fifteen minutes status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}
}

func TestSignInRefusesThrottledAttemptsFasterThanAWrongPasswordCosts(t *testing.T) {
	program := testapp.New(t, testapp.Options{})
	signUp(t, program.Server.URL, testEmail, testPassword)
	var wrongSamples []time.Duration
	for range timingSamplesPerPath {
		wrong, took := timedSignIn(t, program.Server.URL, testEmail, wrongPassword)
		assertUnauthorized(t, wrong, signInRefusedCode)
		wrongSamples = append(wrongSamples, took)
	}
	failSignIns(t, program, testEmail, throttleFailureLimit-timingSamplesPerPath, 0)
	var refusedSamples []time.Duration
	for range timingSamplesPerPath {
		refused, took := timedSignIn(t, program.Server.URL, testEmail, wrongPassword)
		if refused.status != http.StatusTooManyRequests {
			t.Fatalf("throttled attempt status = %d, want %d; body %s", refused.status, http.StatusTooManyRequests, refused.body)
		}
		refusedSamples = append(refusedSamples, took)
	}

	if fastestOf(refusedSamples)*2 >= fastestOf(wrongSamples) {
		t.Errorf("fastest throttled attempt took %s, want under half of the fastest wrong password's %s", fastestOf(refusedSamples), fastestOf(wrongSamples))
	}
}

func TestSignInKeepsRefusingAfterARestartOnTheSameDatabase(t *testing.T) {
	t.Parallel()
	first := testapp.New(t, testapp.Options{})
	signUp(t, first.Server.URL, testEmail, testPassword)
	failSignIns(t, first, testEmail, 5, 0)
	second := testapp.New(t, testapp.Options{DatabasePath: first.DatabasePath, Clock: first.Clock})

	got := signIn(t, second.Server.URL, testEmail, testPassword)

	if got.status != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want %d after restart; body %s", got.status, http.StatusTooManyRequests, got.body)
	}
}
