package accounts

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errPurgeStorage = errors.New("purge store failed")

type failingPurgeStore struct {
	*fakeStore
}

func (f failingPurgeStore) PurgeStale(context.Context, PurgeCutoffs) error {
	return errPurgeStorage
}

func TestPurgeStaleReturnsTheStoreErrorAndKeepsSessions(t *testing.T) {
	store := newFakeStore()
	clock := &testClock{current: testStart}
	service := newTestService(t, failingPurgeStore{fakeStore: store}, clock)
	store.storeSession(t, Account{ID: "account-1"}, "expired-token", testStart.Add(-time.Hour))

	err := service.PurgeStale(context.Background())

	if !errors.Is(err, errPurgeStorage) {
		t.Fatalf("PurgeStale error = %v, want the store error", err)
	}
	if got := store.sessionCount(); got != 1 {
		t.Fatalf("sessions after failed purge = %d, want 1", got)
	}
}
