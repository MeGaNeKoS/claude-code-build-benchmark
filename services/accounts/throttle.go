package accounts

import (
	"slices"
	"time"
)

const (
	signInWindow       = 15 * time.Minute
	signInFailureLimit = 5
	retryUnit          = time.Second
)

func signInAttempt(email Email, now time.Time) SignInAttempt {
	return SignInAttempt{
		Email: email,
		At:    now,
		Since: now.Add(-signInWindow),
		Allow: func(failures []time.Time) error {
			return signInLock(failures, now)
		},
	}
}

func signInLock(failures []time.Time, now time.Time) error {
	recent := recentFailuresOldestFirst(failures, now)
	if len(recent) < signInFailureLimit {
		return nil
	}
	return &SignInLockedError{RetryAfter: retryWait(recent, now)}
}

func recentFailuresOldestFirst(failures []time.Time, now time.Time) []time.Time {
	var recent []time.Time
	for _, at := range failures {
		if now.Sub(at) < signInWindow {
			recent = append(recent, at)
		}
	}
	slices.SortFunc(recent, time.Time.Compare)
	return recent
}

func retryWait(recent []time.Time, now time.Time) time.Duration {
	clearsAt := recent[len(recent)-signInFailureLimit].Add(signInWindow)
	return roundUpToRetryUnit(clearsAt.Sub(now))
}

func roundUpToRetryUnit(wait time.Duration) time.Duration {
	return (wait + retryUnit - 1).Truncate(retryUnit)
}
