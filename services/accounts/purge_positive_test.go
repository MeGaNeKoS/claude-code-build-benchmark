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
	store.failures[email] = []time.Time{
		testStart.Add(-16 * time.Minute),
		testStart.Add(-signInWindow),
		recent,
	}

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

func TestPurgeStaleKeepsTheLiveSessionAndASecondPurgeChangesNothing(t *testing.T) {
	const (
		email    Email  = "ann@example.com"
		password string = "correct horse battery"
	)
	store := newFakeStore()
	clock := &testClock{current: testStart}
	service := newTestService(t, store, clock)
	ctx := context.Background()
	mustSignUp(t, service, string(email), password)
	token := mustSignIn(t, service, string(email), password)
	account, err := store.AccountByEmail(ctx, email)
	if err != nil {
		t.Fatalf("AccountByEmail: %v", err)
	}
	store.storeSession(t, account, "expired-token", testStart.Add(-time.Hour))
	store.storeSession(t, account, "expiring-now-token", testStart)
	store.storeSession(t, account, "one-second-token", testStart.Add(time.Second))
	store.failures[email] = []time.Time{
		testStart.Add(-16 * time.Minute),
		testStart.Add(-signInWindow),
		testStart.Add(-(signInWindow - time.Second)),
	}

	if err := service.PurgeStale(ctx); err != nil {
		t.Fatalf("first PurgeStale: %v", err)
	}

	if got := store.sessionCount(); got != 2 {
		t.Fatalf("sessions after first purge = %d, want the live sign-in and the one-second session", got)
	}
	if got := store.failureCount(email); got != 1 {
		t.Fatalf("failures after first purge = %d, want only the 14:59 failure", got)
	}
	if _, err := service.Authenticate(ctx, token); err != nil {
		t.Fatalf("Authenticate after purge: %v", err)
	}

	if err := service.PurgeStale(ctx); err != nil {
		t.Fatalf("second PurgeStale: %v", err)
	}

	if got := store.sessionCount(); got != 2 {
		t.Fatalf("sessions after second purge = %d, want 2", got)
	}
	if got := store.failureCount(email); got != 1 {
		t.Fatalf("failures after second purge = %d, want 1", got)
	}
	if _, err := service.Authenticate(ctx, token); err != nil {
		t.Fatalf("Authenticate after second purge: %v", err)
	}
}
