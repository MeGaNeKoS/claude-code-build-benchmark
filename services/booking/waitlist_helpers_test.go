package booking

import (
	"testing"
	"time"

	"roombooking/services/accounts"
)

const joinNowText = "2026-06-01T07:30:00Z"

func fullRoomStore() *fakeStore {
	return &fakeStore{
		rooms: []Room{{ID: "room-1", Name: "Blue", Capacity: 1, Hours: openEveryDay}},
		bookings: []Booking{
			{ID: "b-other", Account: "account-2", RoomID: "room-1", Start: juneAt(2, 10), State: StateConfirmed, CreatedAt: juneAt(0, 9)},
		},
	}
}

func emptyRoomStore() *fakeStore {
	return &fakeStore{
		rooms: []Room{{ID: "room-1", Name: "Blue", Capacity: 1, Hours: openEveryDay}},
	}
}

func entryAt(id EntryID, account accounts.AccountID, room RoomID, start time.Time, state EntryState) WaitingEntry {
	return WaitingEntry{ID: id, Account: account, RoomID: room, Start: start, State: state, JoinedAt: juneAt(0, 9)}
}

func sameEntry(got, want WaitingEntry) bool {
	return got.ID == want.ID &&
		got.Account == want.Account &&
		got.RoomID == want.RoomID &&
		got.State == want.State &&
		got.Start.Equal(want.Start) &&
		got.JoinedAt.Equal(want.JoinedAt) &&
		got.EndedAt.Equal(want.EndedAt)
}

func mustEntryJoinedAt(t *testing.T) time.Time {
	t.Helper()
	return mustParseInstant(t, joinNowText)
}

func assertListedEntryIDs(t *testing.T, listed []EntryListing, want []EntryID) {
	t.Helper()
	if len(listed) != len(want) {
		t.Fatalf("listed %d entries, want %d: %+v", len(listed), len(want), listed)
	}
	for index, listing := range listed {
		if listing.Entry.ID != want[index] {
			t.Fatalf("listing %d is %s, want %s", index, listing.Entry.ID, want[index])
		}
	}
}
