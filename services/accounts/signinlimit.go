package accounts

import "time"

const (
	maxFailedSignIns   = 5
	failedSignInWindow = 15 * time.Minute
)

type SignInAttempt struct {
	Email       Email
	At          time.Time
	WindowStart time.Time
	Limit       int
}

func newSignInAttempt(email Email, now time.Time) SignInAttempt {
	return SignInAttempt{
		Email:       email,
		At:          now,
		WindowStart: now.Add(-failedSignInWindow),
		Limit:       maxFailedSignIns,
	}
}
