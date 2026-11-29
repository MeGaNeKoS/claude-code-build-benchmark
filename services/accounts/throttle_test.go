package accounts

import (
	"errors"
	"testing"
	"time"
)

func TestCheckThrottleRefusesOnlyWhileFiveFailuresAreInsideTheWindow(t *testing.T) {
	start := time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)
	rows := []struct {
		name        string
		failures    []time.Time
		now         time.Time
		wantRefused bool
		wantRetry   time.Duration
	}{
		{name: "no failures", now: start},
		{name: "four failures", failures: failuresFrom(start, 4, time.Minute), now: start.Add(4 * time.Minute)},
		{name: "five failures", failures: failuresFrom(start, 5, time.Minute), now: start.Add(4 * time.Minute), wantRefused: true, wantRetry: 11 * time.Minute},
		{name: "six failures, the oldest outside the window", failures: failuresFrom(start, 6, time.Minute), now: start.Add(5 * time.Minute), wantRefused: true, wantRetry: 11 * time.Minute},
		{name: "five failures exactly fifteen minutes old", failures: failuresFrom(start, 5, time.Minute), now: start.Add(ThrottleWindow)},
		{name: "five failures one second short of fifteen minutes", failures: failuresFrom(start, 5, time.Minute), now: start.Add(ThrottleWindow - time.Second), wantRefused: true, wantRetry: time.Second},
		{name: "five failures spread four minutes apart at the sixth attempt", failures: failuresFrom(start, 5, 4*time.Minute), now: start.Add(16 * time.Minute)},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			err := checkThrottle(row.failures, row.now)

			if !row.wantRefused {
				if err != nil {
					t.Fatalf("checkThrottle = %v, want nil", err)
				}
				return
			}
			var refused *TooManyAttemptsError
			if !errors.As(err, &refused) {
				t.Fatalf("checkThrottle = %v, want a *TooManyAttemptsError", err)
			}
			if refused.RetryAfter != row.wantRetry {
				t.Errorf("RetryAfter = %s, want %s", refused.RetryAfter, row.wantRetry)
			}
		})
	}
}

func failuresFrom(start time.Time, count int, spacing time.Duration) []time.Time {
	failures := make([]time.Time, 0, count)
	for index := range count {
		failures = append(failures, start.Add(time.Duration(index)*spacing))
	}
	return failures
}
