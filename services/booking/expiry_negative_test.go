package booking

import (
	"context"
	"errors"
	"testing"
)

var errExpiryStorage = errors.New("expiry store failed")

type failingExpiryStore struct {
	*fakeStore
}

func (f failingExpiryStore) ExpireEntries(context.Context, EntryExpiry) error {
	return errExpiryStorage
}

func TestExpireStartedEntriesReturnsTheStoreError(t *testing.T) {
	store := &fakeStore{entries: expiryFixtureEntries()}
	service := bookingRig(failingExpiryStore{fakeStore: store}, testStart)

	err := service.ExpireStartedEntries(context.Background())
	if !errors.Is(err, errExpiryStorage) {
		t.Fatalf("ExpireStartedEntries error = %v, want the store error", err)
	}
	if store.entries[0].State != EntryWaiting {
		t.Fatalf("entry-past state = %s, want waiting after the failed run", store.entries[0].State)
	}
}
