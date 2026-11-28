package booking

import (
	"context"
	"errors"
	"testing"
)

func TestBookRefusesAndStoresNothing(t *testing.T) {
	otherAccount := Booking{ID: "booking-0", Account: "account-2", RoomID: "room-1", Start: mustParseInstant(t, "2026-06-01T10:00:00Z"), State: StateConfirmed}
	sameAccountOtherRoom := Booking{ID: "booking-0", Account: "account-1", RoomID: "room-2", Start: mustParseInstant(t, "2026-06-01T10:00:00Z"), State: StateConfirmed}
	rows := []struct {
		name     string
		rooms    []Room
		existing []Booking
		now      string
		start    string
		want     error
	}{
		{"room missing", nil, nil, "2026-06-01T07:30:00Z", "2026-06-01T10:00:00Z", ErrRoomNotFound},
		{"off the hour", []Room{{ID: "room-1", Capacity: 2, Hours: validHours}}, nil, "2026-06-01T07:30:00Z", "2026-06-01T10:30:00Z", ErrSlotNotOnHour},
		{"closed", []Room{{ID: "room-1", Capacity: 2, Hours: validHours}}, nil, "2026-06-01T07:30:00Z", "2026-06-01T18:00:00Z", ErrSlotClosed},
		{"started", []Room{{ID: "room-1", Capacity: 2, Hours: validHours}}, nil, "2026-06-01T10:00:00Z", "2026-06-01T10:00:00Z", ErrSlotStarted},
		{"too far ahead", []Room{{ID: "room-1", Capacity: 2, Hours: openEveryDay}}, nil, "2026-06-01T07:30:00Z", "2026-07-02T08:00:00Z", ErrSlotTooFarAhead},
		{"same hour in another room", []Room{{ID: "room-1", Capacity: 2, Hours: validHours}, {ID: "room-2", Capacity: 2, Hours: validHours}}, []Booking{sameAccountOtherRoom}, "2026-06-01T07:30:00Z", "2026-06-01T10:00:00Z", ErrAlreadyBookedThisHour},
		{"slot full", []Room{{ID: "room-1", Capacity: 1, Hours: validHours}}, []Booking{otherAccount}, "2026-06-01T07:30:00Z", "2026-06-01T10:00:00Z", ErrSlotFull},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			store := &fakeStore{rooms: row.rooms, bookings: row.existing}
			service := bookingRig(store, mustParseInstant(t, row.now))

			_, err := service.Book(context.Background(), testCaller, "room-1", mustParseInstant(t, row.start))
			if !errors.Is(err, row.want) {
				t.Fatalf("Book error = %v, want %v", err, row.want)
			}
			if len(store.bookings) != len(row.existing) {
				t.Fatalf("refused booking changed the store: %+v", store.bookings)
			}
		})
	}
}

func TestBookRefusesClosedBeforeStarted(t *testing.T) {
	store := &fakeStore{rooms: []Room{{ID: "room-1", Capacity: 2, Hours: validHours}}}
	service := bookingRig(store, mustParseInstant(t, "2026-06-01T08:00:00Z"))

	_, err := service.Book(context.Background(), testCaller, "room-1", mustParseInstant(t, "2026-06-01T07:00:00Z"))
	if !errors.Is(err, ErrSlotClosed) {
		t.Fatalf("Book error = %v, want ErrSlotClosed", err)
	}
}
