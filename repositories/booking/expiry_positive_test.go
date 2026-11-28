package booking

import (
	"context"
	"slices"
	"testing"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

func expireAt(now time.Time) func([]booking.WaitingEntry) ([]booking.WaitingEntry, error) {
	return func(entries []booking.WaitingEntry) ([]booking.WaitingEntry, error) {
		expired := make([]booking.WaitingEntry, 0, len(entries))
		for _, entry := range entries {
			entry.State = booking.EntryExpired
			entry.EndedAt = now
			expired = append(expired, entry)
		}
		return expired, nil
	}
}

func seedExpiryEntries(t *testing.T, fixture testStore) {
	t.Helper()
	seedAccounts(t, fixture.db, "account-a", "account-b")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustInsertWaitingEntry(t, fixture.db, waitingEntryAt("entry-past", "room-1", "account-a", slotAt(11), bookingTestNow()))
	mustInsertWaitingEntry(t, fixture.db, waitingEntryAt("entry-exact", "room-1", "account-a", slotAt(12), bookingTestNow()))
	mustInsertWaitingEntry(t, fixture.db, waitingEntryAt("entry-future", "room-1", "account-b", slotAt(12).Add(time.Second), bookingTestNow()))
	withdrawn := waitingEntryAt("entry-withdrawn", "room-1", "account-b", slotAt(11), bookingTestNow())
	withdrawn.state = "withdrawn"
	mustInsertWaitingEntry(t, fixture.db, withdrawn)
}

func storedEntriesOf(t *testing.T, store *Store, account accounts.AccountID) map[booking.EntryID]booking.WaitingEntry {
	t.Helper()
	listings, err := store.EntriesOf(context.Background(), account, bookingTestNow(), bookingTestNow().AddDate(0, 1, 0))
	if err != nil {
		t.Fatalf("EntriesOf %s: %v", account, err)
	}
	stored := make(map[booking.EntryID]booking.WaitingEntry, len(listings))
	for _, listing := range listings {
		stored[listing.Entry.ID] = listing.Entry
	}
	return stored
}

func TestExpireEntriesEndsOnlyWaitingEntriesThatHaveStarted(t *testing.T) {
	fixture := openTestStore(t)
	seedExpiryEntries(t, fixture)
	now := slotAt(12)

	if err := fixture.store.ExpireEntries(context.Background(), booking.EntryExpiry{StartedBy: now, Decide: expireAt(now)}); err != nil {
		t.Fatalf("ExpireEntries: %v", err)
	}

	want := map[booking.EntryID]booking.EntryState{
		"entry-past":      booking.EntryExpired,
		"entry-exact":     booking.EntryExpired,
		"entry-future":    booking.EntryWaiting,
		"entry-withdrawn": booking.EntryWithdrawn,
	}
	stored := storedEntriesOf(t, fixture.store, "account-a")
	for id, entry := range storedEntriesOf(t, fixture.store, "account-b") {
		stored[id] = entry
	}
	for id, state := range want {
		if stored[id].State != state {
			t.Fatalf("%s state = %s, want %s", id, stored[id].State, state)
		}
	}
	for _, id := range []booking.EntryID{"entry-past", "entry-exact"} {
		if !stored[id].EndedAt.Equal(now) {
			t.Fatalf("%s ended at %v, want %v", id, stored[id].EndedAt, now)
		}
	}
}

func TestExpireEntriesRunTwiceChangesNothing(t *testing.T) {
	fixture := openTestStore(t)
	seedExpiryEntries(t, fixture)
	now := slotAt(12)
	ctx := context.Background()
	if err := fixture.store.ExpireEntries(ctx, booking.EntryExpiry{StartedBy: now, Decide: expireAt(now)}); err != nil {
		t.Fatalf("first ExpireEntries: %v", err)
	}
	before := storedEntriesOf(t, fixture.store, "account-a")
	var decidedOnSecondRun []booking.WaitingEntry

	if err := fixture.store.ExpireEntries(ctx, booking.EntryExpiry{
		StartedBy: now,
		Decide: func(entries []booking.WaitingEntry) ([]booking.WaitingEntry, error) {
			decidedOnSecondRun = slices.Clone(entries)
			return expireAt(now)(entries)
		},
	}); err != nil {
		t.Fatalf("second ExpireEntries: %v", err)
	}

	if len(decidedOnSecondRun) != 0 {
		t.Fatalf("second run decided on %v, want no entries", decidedOnSecondRun)
	}
	after := storedEntriesOf(t, fixture.store, "account-a")
	if !slices.EqualFunc(entryList(before), entryList(after), sameStoredEntry) {
		t.Fatalf("entries after second run = %v, want %v", after, before)
	}
}

func entryList(entries map[booking.EntryID]booking.WaitingEntry) []booking.WaitingEntry {
	list := make([]booking.WaitingEntry, 0, len(entries))
	for _, entry := range entries {
		list = append(list, entry)
	}
	slices.SortFunc(list, func(a, b booking.WaitingEntry) int {
		return compareEntryIDs(a.ID, b.ID)
	})
	return list
}

func compareEntryIDs(a, b booking.EntryID) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

func sameStoredEntry(a, b booking.WaitingEntry) bool {
	return a.ID == b.ID && a.State == b.State && a.EndedAt.Equal(b.EndedAt)
}
