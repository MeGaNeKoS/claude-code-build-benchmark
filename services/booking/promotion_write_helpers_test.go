package booking

import (
	"testing"
	"time"

	"roombooking/services/accounts"
)

var promotionBlueRoom = Room{ID: "room-1", Name: "Blue", Capacity: 1, Hours: openEveryDay}

var promotionGreenRoom = Room{ID: "room-2", Name: "Green", Capacity: 4, Hours: openEveryDay}

var promotionCaller = accounts.Caller{ID: "account-1"}

func promotionStore(bookings []Booking, entries []WaitingEntry) *fakeStore {
	return &fakeStore{
		rooms:    []Room{promotionBlueRoom, promotionGreenRoom},
		bookings: bookings,
		entries:  entries,
	}
}

func confirmedFixture(id BookingID, account accounts.AccountID, room RoomID, start time.Time) Booking {
	return Booking{ID: id, Account: account, RoomID: room, Start: start, State: StateConfirmed, CreatedAt: juneAt(0, 8)}
}

func waitingFixture(id EntryID, account accounts.AccountID, room RoomID, start time.Time, joinedHour int) WaitingEntry {
	return WaitingEntry{ID: id, Account: account, RoomID: room, Start: start, State: EntryWaiting, JoinedAt: juneAt(0, joinedHour)}
}

func confirmedCountAt(store *fakeStore, room RoomID, start time.Time) int {
	count := 0
	for _, booking := range store.bookings {
		if booking.State == StateConfirmed && booking.RoomID == room && booking.Start.Equal(start) {
			count++
		}
	}
	return count
}

func confirmedFor(t *testing.T, store *fakeStore, account accounts.AccountID, room RoomID, start time.Time) Booking {
	t.Helper()
	for _, booking := range store.bookings {
		if booking.State == StateConfirmed && booking.Account == account && booking.RoomID == room && booking.Start.Equal(start) {
			return booking
		}
	}
	t.Fatalf("no confirmed booking of %s in %s at %v", account, room, start)
	return Booking{}
}

func entryStateOf(t *testing.T, store *fakeStore, id EntryID) EntryState {
	t.Helper()
	for _, entry := range store.entries {
		if entry.ID == id {
			return entry.State
		}
	}
	t.Fatalf("no stored entry %s", id)
	return ""
}
