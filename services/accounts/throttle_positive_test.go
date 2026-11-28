package accounts

import (
	"context"
	"testing"
	"time"
)

func TestSignInLockAllowsWhatIsBelowTheLimit(t *testing.T) {
	now := testStart
	rows := []struct {
		name     string
		failures []time.Time
	}{
		{name: "four recent failures", failures: []time.Time{
			now.Add(-1 * time.Minute), now.Add(-2 * time.Minute), now.Add(-3 * time.Minute), now.Add(-4 * time.Minute),
		}},
		{name: "five failures, oldest exactly fifteen minutes old", failures: []time.Time{
			now.Add(-15 * time.Minute), now.Add(-10 * time.Minute), now.Add(-9 * time.Minute), now.Add(-8 * time.Minute), now.Add(-7 * time.Minute),
		}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			if err := signInLock(row.failures, now); err != nil {
				t.Fatalf("signInLock = %v, want nil", err)
			}
		})
	}
}

func TestSignInAttemptsAfterTheWindowPassAndClearFailures(t *testing.T) {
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
	clock.current = testStart.Add(signInWindow + time.Second)

	token, err := service.SignIn(ctx, "ann@example.com", "correct horse battery")

	if err != nil || token == "" {
		t.Fatalf("SignIn after the window = %q, %v; want a token", token, err)
	}
	if count := store.failureCount("ann@example.com"); count != 0 {
		t.Fatalf("failures after a successful sign in = %d, want 0", count)
	}
}
