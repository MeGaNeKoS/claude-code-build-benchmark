package accounts

import (
	"context"
	"slices"
	"sync"
	"testing"
	"time"

	"roombooking/services/accounts"
)

const (
	testConcurrentAttempts = 10
	testFailureLimit       = 5
)

func recordFailure(t *testing.T, store *Store, email accounts.Email, at time.Time) {
	t.Helper()
	attempt := accounts.SignInAttempt{
		Email: email,
		At:    at,
		Since: at.Add(-time.Hour),
		Allow: func([]time.Time) error { return nil },
	}
	if err := store.RecordSignInAttempt(context.Background(), attempt); err != nil {
		t.Fatalf("RecordSignInAttempt(%s): %v", email, err)
	}
}

func TestRecordSignInAttemptPassesOnlyThisEmailsRecentFailures(t *testing.T) {
	ts := openTestStore(t)
	const email = accounts.Email("ann@example.com")
	now := testInstant
	recordFailure(t, ts.store, email, now.Add(-20*time.Minute))
	recordFailure(t, ts.store, email, now.Add(-5*time.Minute))
	recordFailure(t, ts.store, email, now.Add(-1*time.Minute))
	recordFailure(t, ts.store, "bob@example.com", now.Add(-2*time.Minute))
	var received []int64
	attempt := accounts.SignInAttempt{
		Email: email,
		At:    now,
		Since: now.Add(-15 * time.Minute),
		Allow: func(failures []time.Time) error {
			for _, at := range failures {
				received = append(received, at.Unix())
			}
			return nil
		},
	}

	if err := ts.store.RecordSignInAttempt(context.Background(), attempt); err != nil {
		t.Fatalf("RecordSignInAttempt: %v", err)
	}

	slices.Sort(received)
	want := []int64{now.Add(-5 * time.Minute).Unix(), now.Add(-1 * time.Minute).Unix()}
	if !slices.Equal(received, want) {
		t.Errorf("Allow received %v, want %v", received, want)
	}
	if count := countFailures(t, ts.db, email); count != 4 {
		t.Errorf("failures after recording = %d, want 4", count)
	}
}

func TestClearSignInFailuresDeletesOnlyThatEmail(t *testing.T) {
	ts := openTestStore(t)
	recordFailure(t, ts.store, "ann@example.com", testInstant)
	recordFailure(t, ts.store, "bob@example.com", testInstant)

	if err := ts.store.ClearSignInFailures(context.Background(), "ann@example.com"); err != nil {
		t.Fatalf("ClearSignInFailures: %v", err)
	}

	if count := countFailures(t, ts.db, "ann@example.com"); count != 0 {
		t.Errorf("ann failures = %d, want 0", count)
	}
	if count := countFailures(t, ts.db, "bob@example.com"); count != 1 {
		t.Errorf("bob failures = %d, want 1", count)
	}
}

func TestRecordSignInAttemptCapsConcurrentFailuresAtTheLimit(t *testing.T) {
	ts := openTestStore(t)
	const email = accounts.Email("ann@example.com")
	start := make(chan struct{})
	results := make(chan error, testConcurrentAttempts)
	var group sync.WaitGroup
	for range testConcurrentAttempts {
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			results <- ts.store.RecordSignInAttempt(context.Background(), accounts.SignInAttempt{
				Email: email,
				At:    testInstant,
				Since: testInstant.Add(-time.Hour),
				Allow: func(failures []time.Time) error {
					if len(failures) >= testFailureLimit {
						return accounts.ErrBusy
					}
					return nil
				},
			})
		}()
	}
	close(start)

	var recorded, refused int
	deadline := time.After(testConcurrentCreateLimit)
	for range testConcurrentAttempts {
		select {
		case err := <-results:
			if err == nil {
				recorded++
			} else {
				refused++
			}
		case <-deadline:
			t.Fatalf("concurrent attempts did not finish within %v", testConcurrentCreateLimit)
		}
	}
	group.Wait()
	if count := countFailures(t, ts.db, email); count != testFailureLimit {
		t.Errorf("failures = %d, want %d", count, testFailureLimit)
	}
	if refused != testConcurrentAttempts-testFailureLimit {
		t.Errorf("refusals = %d, want %d", refused, testConcurrentAttempts-testFailureLimit)
	}
}
