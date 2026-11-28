package booking

import (
	"context"
	"errors"
	"testing"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

var errExpiryDecision = errors.New("expiry decision refused")

func TestExpireEntriesDecideErrorLeavesEveryEntryWaiting(t *testing.T) {
	fixture := openTestStore(t)
	seedExpiryEntries(t, fixture)
	now := slotAt(12)
	refuse := func([]booking.WaitingEntry) ([]booking.WaitingEntry, error) {
		return nil, errExpiryDecision
	}

	err := fixture.store.ExpireEntries(context.Background(), booking.EntryExpiry{StartedBy: now, Decide: refuse})
	if !errors.Is(err, errExpiryDecision) {
		t.Fatalf("ExpireEntries error = %v, want the decision error", err)
	}
	for _, account := range []accounts.AccountID{"account-a", "account-b"} {
		for id, entry := range storedEntriesOf(t, fixture.store, account) {
			if entry.State != booking.EntryWaiting && id != "entry-withdrawn" {
				t.Fatalf("%s state = %s, want waiting after the refused run", id, entry.State)
			}
		}
	}
}

func TestExpireEntriesReturnsStorageBusyWhileWriteLockIsHeld(t *testing.T) {
	fixture := openTestStore(t)
	seedExpiryEntries(t, fixture)
	holdWriteLock(t, fixture.path)
	decided := false
	now := slotAt(12)
	decide := func(entries []booking.WaitingEntry) ([]booking.WaitingEntry, error) {
		decided = true
		return expireAt(now)(entries)
	}

	results := callsWithin(t, 15*time.Second, []func() error{
		func() error {
			return fixture.store.ExpireEntries(context.Background(), booking.EntryExpiry{StartedBy: now, Decide: decide})
		},
	})

	if !errors.Is(results[0], booking.ErrStorageBusy) {
		t.Fatalf("ExpireEntries error = %v, want ErrStorageBusy", results[0])
	}
	if decided {
		t.Fatal("ExpireEntries called Decide without the write lock")
	}
}
