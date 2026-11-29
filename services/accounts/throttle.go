package accounts

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

const (
	ThrottleWindow      = 15 * time.Minute
	throttleMaxFailures = 5
)

type TooManyAttemptsError struct {
	RetryAfter time.Duration
}

func (e *TooManyAttemptsError) Error() string {
	return fmt.Sprintf("too many failed sign ins, retry after %s", e.RetryAfter)
}

func signInKey(rawEmail string) string {
	if email, err := ParseEmail(rawEmail); err == nil {
		return string(email)
	}
	return strings.ToLower(strings.TrimSpace(rawEmail))
}

func checkThrottle(failures []time.Time, now time.Time) error {
	windowStart := now.Add(-ThrottleWindow)
	var recent []time.Time
	for _, failure := range failures {
		if failure.After(windowStart) {
			recent = append(recent, failure)
		}
	}
	if len(recent) < throttleMaxFailures {
		return nil
	}
	slices.SortFunc(recent, func(a, b time.Time) int { return a.Compare(b) })
	oldestOfNewest := recent[len(recent)-throttleMaxFailures]
	return &TooManyAttemptsError{RetryAfter: oldestOfNewest.Add(ThrottleWindow).Sub(now)}
}
