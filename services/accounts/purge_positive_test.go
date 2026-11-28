package accounts

import (
	"context"
	"testing"
	"time"
)

func TestPurgeStaleDeletesSessionsAtOrBeforeNow(t *testing.T) {
	store := newFakeStore()
	clock := &testClock{current: testStart}
	service := newTestService(t, store, clock)
	account := Account{ID: "account-1"}
	store.storeSession(t, account, "expired-token", testStart.Add(-time.Hour))
	store.storeSession(t, account, "expiring-now-token", testStart)
	store.storeSession(t, account, "live-token", testStart.Add(time.Second))

	if err := service.PurgeStale(context.Background()); err != nil {
		t.Fatalf("PurgeStale: %v", err)
	}

	if got := store.sessionCount(); got != 1 {
		t.Fatalf("sessions after purge = %d, want only the live one", got)
	}
	if _, err := store.SessionByTokenHash(context.Background(), hashToken("live-token")); err != nil {
		t.Fatalf("live session removed: %v", err)
	}
}

func TestPurgeStaleDeletesFailuresAtOrBeforeTheSignInWindowStart(t *testing.T) {
	store := newFakeStore()
	clock := &testClock{current: testStart}
	service := newTestService(t, store, clock)
	const email Email = "ann@example.com"
	recent := testStart.Add(-(signInWindow - time.Second))
	store.failures[email] = []time.Time{testStart.Add(-signInWindow), recent}

	if err := service.PurgeStale(context.Background()); err != nil {
		t.Fatalf("PurgeStale: %v", err)
	}

	if got := store.failureCount(email); got != 1 {
		t.Fatalf("failures after purge = %d, want only the one inside the window", got)
	}
	if kept := store.failures[email][0]; !kept.Equal(recent) {
		t.Fatalf("kept failure at %v, want %v", kept, recent)
	}
}
