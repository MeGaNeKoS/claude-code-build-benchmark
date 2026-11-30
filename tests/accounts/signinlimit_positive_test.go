package accounts_test

import (
	"net/http"
	"testing"
	"time"
)

const (
	memberEmailForLimit = "member@example.test"
	signInWindow        = 15 * time.Minute
	lockLiftSlack       = time.Second
)

func TestLockLiftsOnceFailuresLeaveTheWindow(t *testing.T) {
	instance := signedUpInstance(t)
	failSignIns(t, instance, anaEmail, failuresBeforeLock)
	instance.Clock.Advance(signInWindow + lockLiftSlack - failureSpacing*failuresBeforeLock)
	signInRequest(t, instance, anaEmail, anaPassword).RequireStatus(t, http.StatusCreated)
}

func TestSuccessfulSignInClearsTheFailureCount(t *testing.T) {
	instance := signedUpInstance(t)
	failSignIns(t, instance, anaEmail, 4)
	signInRequest(t, instance, anaEmail, anaPassword).RequireStatus(t, http.StatusCreated)
	failSignIns(t, instance, anaEmail, 4)
	signInRequest(t, instance, anaEmail, anaPassword).RequireStatus(t, http.StatusCreated)
}

func TestLockOnOneEmailDoesNotLockAnotherAccount(t *testing.T) {
	instance := signedUpInstance(t)
	instance.SignUp(t, memberEmailForLimit, anaPassword)
	failSignIns(t, instance, anaEmail, failuresBeforeLock)
	signInRequest(t, instance, memberEmailForLimit, anaPassword).RequireStatus(t, http.StatusCreated)
}
