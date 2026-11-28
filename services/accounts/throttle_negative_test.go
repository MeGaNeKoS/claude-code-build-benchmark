package accounts

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSignInLockRefusesWithRetryAfterUntilFewerThanLimitRemain(t *testing.T) {
	now := testStart
	rows := []struct {
		name      string
		failures  []time.Time
		wantAfter time.Duration
	}{
		{
			name: "five failures, oldest fourteen minutes fifty nine seconds old",
			failures: []time.Time{
				now.Add(-(signInWindow - time.Second)), now.Add(-10 * time.Minute), now.Add(-9 * time.Minute), now.Add(-8 * time.Minute), now.Add(-7 * time.Minute),
			},
			wantAfter: time.Second,
		},
		{
			name: "six failures, locked until the second oldest ages out",
			failures: []time.Time{
				now.Add(-14 * time.Minute), now.Add(-13 * time.Minute), now.Add(-12 * time.Minute), now.Add(-11 * time.Minute), now.Add(-10 * time.Minute), now.Add(-9 * time.Minute),
			},
			wantAfter: 2 * time.Minute,
		},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			err := signInLock(row.failures, now)

			var locked *SignInLockedError
			if !errors.As(err, &locked) {
				t.Fatalf("signInLock = %v, want *SignInLockedError", err)
			}
			if locked.RetryAfter != row.wantAfter {
				t.Fatalf("RetryAfter = %v, want %v", locked.RetryAfter, row.wantAfter)
			}
		})
	}
}

func TestSignInRefusesAfterFiveWrongPasswordsAndRecordsNothingWhileLocked(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore()
	clock := &testClock{current: testStart}
	service := newTestService(t, store, clock)
	mustSignUp(t, service, "ann@example.com", "correct horse battery")
	for range signInFailureLimit {
		if _, err := service.SignIn(ctx, "ann@example.com", "wrong horse battery"); err == nil {
			t.Fatal("wrong password signed in")
		}
	}

	_, err := service.SignIn(ctx, "ann@example.com", "correct horse battery")

	var locked *SignInLockedError
	if !errors.As(err, &locked) {
		t.Fatalf("right password while locked = %v, want *SignInLockedError", err)
	}
	if count := store.failureCount("ann@example.com"); count != signInFailureLimit {
		t.Fatalf("failures while locked = %d, want %d", count, signInFailureLimit)
	}
}
