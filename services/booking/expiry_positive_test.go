package booking

import (
	"context"
	"slices"
	"testing"
	"time"
)

type recordingExpiryStore struct {
	*fakeStore
	decided [][]WaitingEntry
}

func (r *recordingExpiryStore) ExpireEntries(ctx context.Context, expiry EntryExpiry) error {
	recorded := expiry
	recorded.Decide = func(entries []WaitingEntry) ([]WaitingEntry, error) {
		r.decided = append(r.decided, slices.Clone(entries))
		return expiry.Decide(entries)
	}
	return r.fakeStore.ExpireEntries(ctx, recorded)
}

func entryStartingAt(id EntryID, start time.Time, state EntryState) WaitingEntry {
	return WaitingEntry{ID: id, Account: "account-1", RoomID: "room-1", Start: start, State: state, JoinedAt: testStart.Add(-time.Hour)}
}

func expiryFixtureEntries() []WaitingEntry {
	return []WaitingEntry{
		entryStartingAt("entry-past", testStart.Add(-time.Hour), EntryWaiting),
		entryStartingAt("entry-exact", testStart, EntryWaiting),
		entryStartingAt("entry-future", testStart.Add(time.Second), EntryWaiting),
		entryStartingAt("entry-withdrawn", testStart.Add(-time.Hour), EntryWithdrawn),
	}
}

func TestExpireStartedEntriesEndsWaitingEntriesThatHaveStarted(t *testing.T) {
	store := &fakeStore{entries: expiryFixtureEntries()}
	service := bookingRig(store, testStart)

	if err := service.ExpireStartedEntries(context.Background()); err != nil {
		t.Fatalf("ExpireStartedEntries: %v", err)
	}

	want := map[EntryID]EntryState{
		"entry-past":      EntryExpired,
		"entry-exact":     EntryExpired,
		"entry-future":    EntryWaiting,
		"entry-withdrawn": EntryWithdrawn,
	}
	for _, entry := range store.entries {
		if entry.State != want[entry.ID] {
			t.Fatalf("%s state = %s, want %s", entry.ID, entry.State, want[entry.ID])
		}
		if entry.State == EntryExpired && !entry.EndedAt.Equal(testStart) {
			t.Fatalf("%s ended at %v, want the clock %v", entry.ID, entry.EndedAt, testStart)
		}
	}
}

func TestExpireStartedEntriesRunTwiceChangesNothing(t *testing.T) {
	store := &recordingExpiryStore{fakeStore: &fakeStore{entries: expiryFixtureEntries()}}
	service := bookingRig(store, testStart)
	ctx := context.Background()

	if err := service.ExpireStartedEntries(ctx); err != nil {
		t.Fatalf("first ExpireStartedEntries: %v", err)
	}
	before := slices.Clone(store.entries)
	if err := service.ExpireStartedEntries(ctx); err != nil {
		t.Fatalf("second ExpireStartedEntries: %v", err)
	}

	if len(store.decided) != 2 {
		t.Fatalf("decisions = %d, want 2", len(store.decided))
	}
	if len(store.decided[1]) != 0 {
		t.Fatalf("second run decided on %v, want no entries", store.decided[1])
	}
	if !slices.EqualFunc(store.entries, before, sameEntryState) {
		t.Fatalf("entries after second run = %v, want %v", store.entries, before)
	}
}

func sameEntryState(a, b WaitingEntry) bool {
	return a.ID == b.ID && a.State == b.State && a.EndedAt.Equal(b.EndedAt)
}
