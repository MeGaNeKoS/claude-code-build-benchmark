package accounts

import "time"

const (
	maxSignInFailures   = 5
	signInFailureWindow = 15 * time.Minute
)

type SignInLockedError struct {
	RetryAfter time.Duration
}

func (e *SignInLockedError) Error() string {
	return "sign in is locked for this email"
}

type SignInAttempt struct {
	Email     Email
	AttemptAt time.Time
	Since     time.Time
}

func signInAttempt(email Email, now time.Time) SignInAttempt {
	return SignInAttempt{Email: email, AttemptAt: now, Since: now.Add(-signInFailureWindow)}
}

func refuseWhenLocked(recentFailures []time.Time, now time.Time) error {
	if len(recentFailures) < maxSignInFailures {
		return nil
	}
	oldestCountedFailure := recentFailures[len(recentFailures)-maxSignInFailures]
	lockEnds := oldestCountedFailure.Add(signInFailureWindow)
	return &SignInLockedError{RetryAfter: lockEnds.Sub(now)}
}
