package booking

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRefusedBookingEndsNoWaitingEntry(t *testing.T) {
	at10 := mustParseInstant(t, "2026-06-01T10:00:00Z")
	at11 := mustParseInstant(t, "2026-06-01T11:00:00Z")
	store := &fakeStore{
		rooms: []Room{
			{ID: "room-1", Name: "A", Capacity: 1, Hours: openEveryDay},
			{ID: "room-2", Name: "B", Capacity: 2, Hours: openEveryDay},
			{ID: "room-3", Name: "C", Capacity: 2, Hours: openEveryDay},
		},
		bookings: []Booking{{ID: "booking-0", Account: "account-2", RoomID: "room-1", Start: at10, State: StateConfirmed}},
		entries: []WaitingEntry{
			entryAt("entry-b-10", testCaller.ID, "room-2", at10, EntryWaiting),
			entryAt("entry-c-10", testCaller.ID, "room-3", at10, EntryWaiting),
			entryAt("entry-b-11", testCaller.ID, "room-2", at11, EntryWaiting),
		},
	}

	_, err := bookingRig(store, mustParseInstant(t, "2026-06-01T07:30:00Z")).Book(context.Background(), testCaller, "room-1", at10)
	if !errors.Is(err, ErrSlotFull) {
		t.Fatalf("Book error = %v, want ErrSlotFull", err)
	}
	assertStoredEntry(t, store, "entry-b-10", EntryWaiting, time.Time{})
	assertStoredEntry(t, store, "entry-c-10", EntryWaiting, time.Time{})
	assertStoredEntry(t, store, "entry-b-11", EntryWaiting, time.Time{})
}

func TestRefusedRescheduleEndsNoWaitingEntry(t *testing.T) {
	at11 := mustParseInstant(t, "2026-06-01T11:00:00Z")
	store := &fakeStore{
		rooms: []Room{
			{ID: "room-1", Name: "A", Capacity: 1, Hours: openEveryDay},
			{ID: "room-2", Name: "B", Capacity: 2, Hours: openEveryDay},
		},
		bookings: []Booking{
			changeFixture(t, "booking-7", testCaller.ID, "room-1", "2026-06-01T10:00:00Z"),
			{ID: "booking-8", Account: "account-2", RoomID: "room-1", Start: at11, State: StateConfirmed},
		},
		entries: []WaitingEntry{
			entryAt("entry-b-11", testCaller.ID, "room-2", at11, EntryWaiting),
		},
	}

	_, err := bookingRig(store, mustParseInstant(t, "2026-06-01T07:30:00Z")).RescheduleBooking(context.Background(), testCaller, "booking-7", "room-1", at11)
	if !errors.Is(err, ErrSlotFull) {
		t.Fatalf("RescheduleBooking error = %v, want ErrSlotFull", err)
	}
	assertStoredEntry(t, store, "entry-b-11", EntryWaiting, time.Time{})
}

func TestRefusedRoomDeleteEndsNoWaitingEntry(t *testing.T) {
	at10 := mustParseInstant(t, "2026-06-01T10:00:00Z")
	store := &fakeStore{
		rooms:    []Room{{ID: "room-1", Name: "A", Capacity: 2, Hours: openEveryDay}},
		bookings: []Booking{bookingAt("booking-1", "room-1", at10)},
		entries: []WaitingEntry{
			entryAt("entry-wait-10", testCaller.ID, "room-1", at10, EntryWaiting),
		},
	}

	err := bookingRig(store, mustParseInstant(t, "2026-06-01T07:30:00Z")).DeleteRoom(context.Background(), "room-1")
	if !errors.Is(err, ErrRoomHasFutureBookings) {
		t.Fatalf("DeleteRoom error = %v, want ErrRoomHasFutureBookings", err)
	}
	assertStoredEntry(t, store, "entry-wait-10", EntryWaiting, time.Time{})
}
