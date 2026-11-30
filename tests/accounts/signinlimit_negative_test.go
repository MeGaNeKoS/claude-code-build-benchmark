package accounts_test

import (
	"net/http"
	"sync"
	"testing"
	"time"

	"roombooking/tests/harness"
)

const (
	failuresBeforeLock = 5
	wrongPassword      = "wrong-password!"
	signInLockedCode   = "sign_in_locked"
	raceSignInAttempts = 10
	failureSpacing     = time.Minute
	beforeWindowPasses = 14*time.Minute + 59*time.Second
)

func failSignIns(t *testing.T, instance *harness.Instance, email string, count int) {
	t.Helper()
	for range count {
		signInRequest(t, instance, email, wrongPassword).RequireProblem(t, http.StatusUnauthorized, invalidCredentialsCode)
		instance.Clock.Advance(failureSpacing)
	}
}

func TestSixthAttemptWithRightPasswordIsLockedAfterFiveFailures(t *testing.T) {
	instance := signedUpInstance(t)
	failSignIns(t, instance, anaEmail, failuresBeforeLock)
	signInRequest(t, instance, anaEmail, anaPassword).RequireProblem(t, http.StatusTooManyRequests, signInLockedCode)
}

func TestLockHoldsUntilFifteenMinutesPass(t *testing.T) {
	instance := signedUpInstance(t)
	failSignIns(t, instance, anaEmail, failuresBeforeLock)
	instance.Clock.Advance(beforeWindowPasses - failureSpacing*failuresBeforeLock)
	signInRequest(t, instance, anaEmail, anaPassword).RequireProblem(t, http.StatusTooManyRequests, signInLockedCode)
}

func TestUnregisteredEmailLocksLikeARegisteredOne(t *testing.T) {
	instance := signedUpInstance(t)
	const unregistered = "nobody@example.com"
	failSignIns(t, instance, unregistered, failuresBeforeLock)
	signInRequest(t, instance, unregistered, anaPassword).RequireProblem(t, http.StatusTooManyRequests, signInLockedCode)
}

func TestLockSurvivesRestart(t *testing.T) {
	first := signedUpInstance(t)
	failSignIns(t, first, anaEmail, failuresBeforeLock)
	if err := first.Program.Close(); err != nil {
		t.Fatalf("close first program: %v", err)
	}
	second := harness.Start(t, harness.Options{DBPath: first.DBPath})
	signInRequest(t, second, anaEmail, anaPassword).RequireProblem(t, http.StatusTooManyRequests, signInLockedCode)
}

func TestConcurrentWrongPasswordsCountAtMostFive(t *testing.T) {
	instance := signedUpInstance(t)
	wrongBody := harness.JSONBody(t, map[string]string{"email": anaEmail, "password": wrongPassword})
	responses := make([]harness.Response, raceSignInAttempts)
	errs := make([]error, raceSignInAttempts)
	start := make(chan struct{})
	var wait sync.WaitGroup
	for index := range raceSignInAttempts {
		wait.Go(func() {
			<-start
			responses[index], errs[index] = instance.TryDo(harness.Request{Method: http.MethodPost, Path: "/sessions", Body: wrongBody})
		})
	}
	close(start)
	wait.Wait()
	refused, locked := 0, 0
	for index, response := range responses {
		if errs[index] != nil {
			t.Fatalf("attempt %d: %v", index, errs[index])
		}
		switch response.Status {
		case http.StatusUnauthorized:
			refused++
		case http.StatusTooManyRequests:
			locked++
		default:
			t.Errorf("attempt %d status %d, want 401 or 429: %s", index, response.Status, response.Body)
		}
	}
	if refused > failuresBeforeLock {
		t.Errorf("%d attempts counted as failures, want at most %d", refused, failuresBeforeLock)
	}
	if refused+locked != raceSignInAttempts {
		t.Errorf("%d refused and %d locked, want %d in total", refused, locked, raceSignInAttempts)
	}
	signInRequest(t, instance, anaEmail, anaPassword).RequireProblem(t, http.StatusTooManyRequests, signInLockedCode)
}
