package booking

import (
	"context"
	"slices"
	"testing"
	"time"
)

func storedEntryNamed(t *testing.T, store *fakeStore, id EntryID) WaitingEntry {
	t.Helper()
	index := slices.IndexFunc(store.entries, func(entry WaitingEntry) bool { return entry.ID == id })
	if index < 0 {
		t.Fatalf("no stored entry %s", id)
	}
	return store.entries[index]
}

func assertStoredEntry(t *testing.T, store *fakeStore, id EntryID, wantState EntryState, wantEnded time.Time) {
	t.Helper()
	entry := storedEntryNamed(t, store, id)
	if entry.State != wantState || !entry.EndedAt.Equal(wantEnded) {
		t.Fatalf("entry %s = state %s ended %v, want state %s ended %v", id, entry.State, entry.EndedAt, wantState, wantEnded)
	}
}

func TestBookDropsTheHoldersWaitingEntriesAtThatHour(t *testing.T) {
	now := mustParseInstant(t, "2026-06-01T07:30:00Z")
	at10 := mustParseInstant(t, "2026-06-01T10:00:00Z")
	at11 := mustParseInstant(t, "2026-06-01T11:00:00Z")
	store := &fakeStore{
		rooms: []Room{
			{ID: "room-1", Name: "A", Capacity: 2, Hours: openEveryDay},
			{ID: "room-2", Name: "B", Capacity: 2, Hours: openEveryDay},
			{ID: "room-3", Name: "C", Capacity: 2, Hours: openEveryDay},
		},
		entries: []WaitingEntry{
			entryAt("entry-b-10", testCaller.ID, "room-2", at10, EntryWaiting),
			entryAt("entry-c-10", testCaller.ID, "room-3", at10, EntryWaiting),
			entryAt("entry-b-11", testCaller.ID, "room-2", at11, EntryWaiting),
		},
	}

	if _, err := bookingRig(store, now).Book(context.Background(), testCaller, "room-1", at10); err != nil {
		t.Fatalf("Book: %v", err)
	}
	assertStoredEntry(t, store, "entry-b-10", EntryDropped, now)
	assertStoredEntry(t, store, "entry-c-10", EntryDropped, now)
	assertStoredEntry(t, store, "entry-b-11", EntryWaiting, time.Time{})
}

func TestRescheduleDropsTheHoldersWaitingEntriesAtTheTargetHour(t *testing.T) {
	now := mustParseInstant(t, "2026-06-01T07:30:00Z")
	at10 := mustParseInstant(t, "2026-06-01T10:00:00Z")
	at11 := mustParseInstant(t, "2026-06-01T11:00:00Z")
	store := &fakeStore{
		rooms: []Room{
			{ID: "room-1", Name: "A", Capacity: 2, Hours: openEveryDay},
			{ID: "room-2", Name: "B", Capacity: 2, Hours: openEveryDay},
			{ID: "room-3", Name: "C", Capacity: 2, Hours: openEveryDay},
		},
		bookings: []Booking{changeFixture(t, "booking-7", testCaller.ID, "room-1", "2026-06-01T10:00:00Z")},
		entries: []WaitingEntry{
			entryAt("entry-b-11", testCaller.ID, "room-2", at11, EntryWaiting),
			entryAt("entry-c-10", testCaller.ID, "room-3", at10, EntryWaiting),
		},
	}

	if _, err := bookingRig(store, now).RescheduleBooking(context.Background(), testCaller, "booking-7", "room-1", at11); err != nil {
		t.Fatalf("RescheduleBooking: %v", err)
	}
	assertStoredEntry(t, store, "entry-b-11", EntryDropped, now)
	assertStoredEntry(t, store, "entry-c-10", EntryWaiting, time.Time{})
}

func TestDeleteRoomDropsEveryWaitingEntryOfTheRoomAndKeepsEndedOnes(t *testing.T) {
	now := mustParseInstant(t, "2026-06-01T07:30:00Z")
	withdrawnAt := mustParseInstant(t, "2026-06-01T06:00:00Z")
	withdrawn := entryAt("entry-withdrawn", testCaller.ID, "room-1", mustParseInstant(t, "2026-06-01T12:00:00Z"), EntryWithdrawn)
	withdrawn.EndedAt = withdrawnAt
	store := &fakeStore{
		rooms: []Room{
			{ID: "room-1", Name: "A", Capacity: 2, Hours: openEveryDay},
			{ID: "room-2", Name: "B", Capacity: 2, Hours: openEveryDay},
		},
		entries: []WaitingEntry{
			entryAt("entry-wait-10", testCaller.ID, "room-1", mustParseInstant(t, "2026-06-01T10:00:00Z"), EntryWaiting),
			entryAt("entry-wait-11", "account-2", "room-1", mustParseInstant(t, "2026-06-01T11:00:00Z"), EntryWaiting),
			entryAt("entry-started", testCaller.ID, "room-1", mustParseInstant(t, "2026-06-01T07:00:00Z"), EntryWaiting),
			withdrawn,
			entryAt("entry-other-room", testCaller.ID, "room-2", mustParseInstant(t, "2026-06-01T10:00:00Z"), EntryWaiting),
		},
	}

	if err := bookingRig(store, now).DeleteRoom(context.Background(), "room-1"); err != nil {
		t.Fatalf("DeleteRoom: %v", err)
	}
	assertStoredEntry(t, store, "entry-wait-10", EntryDropped, now)
	assertStoredEntry(t, store, "entry-wait-11", EntryDropped, now)
	assertStoredEntry(t, store, "entry-started", EntryDropped, now)
	assertStoredEntry(t, store, "entry-withdrawn", EntryWithdrawn, withdrawnAt)
	assertStoredEntry(t, store, "entry-other-room", EntryWaiting, time.Time{})
}
