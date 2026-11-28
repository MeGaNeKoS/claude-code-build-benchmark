package rest

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"roombooking/services/accounts"
)

const (
	testLockedWait       = 10 * time.Minute
	testRetryAfterMinute = "600"
	testRetryAfterRound  = "2"
)

func TestToAppErrorMapsAccountsErrorsToProblems(t *testing.T) {
	rows := []struct {
		name   string
		err    error
		code   string
		status int
	}{
		{name: "busy", err: accounts.ErrBusy, code: "service_busy", status: http.StatusServiceUnavailable},
		{name: "storage busy", err: accounts.ErrStorageBusy, code: "storage_unavailable", status: http.StatusServiceUnavailable},
		{name: "email taken", err: accounts.ErrEmailTaken, code: "email_taken", status: http.StatusConflict},
		{name: "invalid credentials", err: accounts.ErrInvalidCredentials, code: "invalid_credentials", status: http.StatusUnauthorized},
		{name: "unauthenticated", err: accounts.ErrUnauthenticated, code: "authorization_invalid", status: http.StatusUnauthorized},
		{
			name:   "validation",
			err:    &accounts.ValidationError{Fields: []accounts.FieldProblem{{Field: "email", Code: "invalid_email"}}},
			code:   "validation_failed",
			status: http.StatusUnprocessableEntity,
		},
		{
			name:   "sign in locked",
			err:    &accounts.SignInLockedError{RetryAfter: testLockedWait},
			code:   "sign_in_locked",
			status: http.StatusTooManyRequests,
		},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			var appErr *AppError
			if !errors.As(toAppError(row.err), &appErr) {
				t.Fatalf("toAppError(%v) is not an AppError", row.err)
			}
			if appErr.ProblemCode.Code != row.code || appErr.ProblemCode.Status != row.status {
				t.Fatalf("problem = %s %d, want %s %d", appErr.ProblemCode.Code, appErr.ProblemCode.Status, row.code, row.status)
			}
		})
	}
}

func TestToAppErrorCarriesTheSignInWaitAndFieldProblems(t *testing.T) {
	var appErr *AppError
	if !errors.As(toAppError(&accounts.SignInLockedError{RetryAfter: testLockedWait}), &appErr) || appErr.RetryAfter != testLockedWait {
		t.Fatalf("RetryAfter = %v, want %v", appErr, testLockedWait)
	}
	validation := &accounts.ValidationError{Fields: []accounts.FieldProblem{{Field: "password", Code: "password_length"}}}
	if !errors.As(toAppError(validation), &appErr) || len(appErr.FieldErrors) != 1 || appErr.FieldErrors[0].Field != "password" {
		t.Fatalf("field errors = %+v, want one password problem", appErr)
	}
}

func TestWriteProblemSetsRetryAfterInWholeSecondsRoundedUp(t *testing.T) {
	rows := []struct {
		name       string
		retryAfter time.Duration
		want       string
	}{
		{name: "ten minutes", retryAfter: testLockedWait, want: testRetryAfterMinute},
		{name: "one and a half seconds", retryAfter: 1500 * time.Millisecond, want: testRetryAfterRound},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			WriteProblem(recorder, testRequestID, &AppError{ProblemCode: SignInLocked, Detail: "locked", RetryAfter: row.retryAfter})

			if got := recorder.Header().Get("Retry-After"); got != row.want {
				t.Fatalf("Retry-After = %q, want %q", got, row.want)
			}
		})
	}
}
