package accounts

import (
	"context"
	"errors"
	"testing"
	"time"

	"roombooking/services/accounts"
)

func TestRecordSignInAttemptWritesNothingWhenAllowRefuses(t *testing.T) {
	ts := openTestStore(t)
	refusal := &accounts.SignInLockedError{RetryAfter: time.Second}
	attempt := accounts.SignInAttempt{
		Email: "ann@example.com",
		At:    testInstant,
		Since: testInstant.Add(-time.Hour),
		Allow: func([]time.Time) error { return refusal },
	}

	err := ts.store.RecordSignInAttempt(context.Background(), attempt)

	if !errors.Is(err, refusal) {
		t.Fatalf("RecordSignInAttempt error = %v, want the refusal", err)
	}
	if count := countFailures(t, ts.db, "ann@example.com"); count != 0 {
		t.Errorf("failures after refusal = %d, want 0", count)
	}
}
