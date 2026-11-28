package accounts

import (
	"context"
	"testing"
	"time"

	"roombooking/services/accounts"
)

var purgeTestNow = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

func purgeTestCutoffs() accounts.PurgeCutoffs {
	return accounts.PurgeCutoffs{
		SessionsExpiredBy:  purgeTestNow,
		FailuresAtOrBefore: purgeTestNow.Add(-15 * time.Minute),
	}
}

func insertSessionExpiringAt(t *testing.T, ts testStore, hash accounts.TokenHash, expiresAt time.Time) {
	t.Helper()
	session := accounts.Session{TokenHash: hash, AccountID: "acc1", ExpiresAt: expiresAt}
	if err := ts.store.CreateSession(context.Background(), session); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
}

func insertFailureAt(t *testing.T, ts testStore, email accounts.Email, at time.Time) {
	t.Helper()
	if _, err := ts.db.ExecContext(context.Background(),
		`INSERT INTO sign_in_failures (email, failed_at) VALUES (?, ?)`, string(email), at.Unix()); err != nil {
		t.Fatalf("insert failure: %v", err)
	}
}

func countRows(t *testing.T, ts testStore, query string) int {
	t.Helper()
	var count int
	if err := ts.db.QueryRowContext(context.Background(), query).Scan(&count); err != nil {
		t.Fatalf("count %q: %v", query, err)
	}
	return count
}

func TestPurgeStaleDeletesSessionsAndFailuresAtOrBeforeCutoffs(t *testing.T) {
	ts := openTestStore(t)
	mustCreateAccount(t, ts.store, testAccount("acc1", "ann@example.com"))
	insertSessionExpiringAt(t, ts, accounts.TokenHash{1}, purgeTestNow.Add(-time.Hour))
	insertSessionExpiringAt(t, ts, accounts.TokenHash{2}, purgeTestNow)
	insertSessionExpiringAt(t, ts, accounts.TokenHash{3}, purgeTestNow.Add(time.Second))
	insertFailureAt(t, ts, "ann@example.com", purgeTestNow.Add(-15*time.Minute))
	insertFailureAt(t, ts, "ann@example.com", purgeTestNow.Add(-15*time.Minute-time.Second))
	insertFailureAt(t, ts, "ann@example.com", purgeTestNow.Add(-14*time.Minute-59*time.Second))

	if err := ts.store.PurgeStale(context.Background(), purgeTestCutoffs()); err != nil {
		t.Fatalf("PurgeStale: %v", err)
	}

	if got := countRows(t, ts, `SELECT COUNT(*) FROM sessions`); got != 1 {
		t.Fatalf("sessions after purge = %d, want 1", got)
	}
	if got := countRows(t, ts, `SELECT COUNT(*) FROM sign_in_failures`); got != 1 {
		t.Fatalf("failures after purge = %d, want 1", got)
	}
}
