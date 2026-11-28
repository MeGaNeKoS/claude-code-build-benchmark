package booking

import (
	"context"
	"errors"
	"testing"

	"roombooking/services/accounts"
)

func TestRescheduleBookingRefusesAndStoresNothing(t *testing.T) {
	twoRooms := []Room{{ID: "room-1", Capacity: 2, Hours: validHours}, {ID: "room-2", Capacity: 2, Hours: validHours}}
	moving := changeFixture(t, "booking-7", testCaller.ID, "room-1", "2026-06-01T10:00:00Z")
	cancelled := moving
	cancelled.State = StateCancelled
	startedBooking := changeFixture(t, "booking-7", testCaller.ID, "room-1", "2026-06-01T07:00:00Z")
	heldElsewhere := changeFixture(t, "booking-8", testCaller.ID, "room-2", "2026-06-01T10:00:00Z")
	otherMovesIn := changeFixture(t, "booking-9", testCaller.ID, "room-1", "2026-06-01T11:00:00Z")
	fullRoomHolder := changeFixture(t, "booking-10", "account-2", "room-2", "2026-06-01T10:00:00Z")

	rows := []struct {
		name     string
		rooms    []Room
		bookings []Booking
		roomID   RoomID
		start    string
		want     error
	}{
		{"cancelled booking", twoRooms, []Booking{cancelled}, "room-2", "2026-06-01T11:00:00Z", ErrBookingCancelled},
		{"current start has passed", twoRooms, []Booking{startedBooking}, "room-2", "2026-06-01T11:00:00Z", ErrSlotStarted},
		{"same room and start", twoRooms, []Booking{moving}, "room-1", "2026-06-01T10:00:00Z", ErrRescheduleUnchanged},
		{"target room missing", []Room{{ID: "room-1", Capacity: 2, Hours: validHours}}, []Booking{moving}, "room-9", "2026-06-01T11:00:00Z", ErrRoomNotFound},
		{"target off the hour", twoRooms, []Booking{moving}, "room-2", "2026-06-01T11:30:00Z", ErrSlotNotOnHour},
		{"target closed", twoRooms, []Booking{moving}, "room-2", "2026-06-01T18:00:00Z", ErrSlotClosed},
		{"target full", []Room{{ID: "room-1", Capacity: 2, Hours: validHours}, {ID: "room-2", Capacity: 1, Hours: validHours}}, []Booking{moving, fullRoomHolder}, "room-2", "2026-06-01T10:00:00Z", ErrSlotFull},
		{"same hour in another room", twoRooms, []Booking{moving, heldElsewhere}, "room-2", "2026-06-01T10:00:00Z", ErrAlreadyBookedThisHour},
		{"another hour already held here", twoRooms, []Booking{moving, otherMovesIn}, "room-1", "2026-06-01T11:00:00Z", ErrAlreadyBookedThisHour},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			store := &fakeStore{rooms: row.rooms, bookings: row.bookings}
			service := bookingRig(store, mustParseInstant(t, "2026-06-01T07:30:00Z"))

			_, err := service.RescheduleBooking(context.Background(), testCaller, "booking-7", row.roomID, mustParseInstant(t, row.start))
			if !errors.Is(err, row.want) {
				t.Fatalf("RescheduleBooking error = %v, want %v", err, row.want)
			}
			if !sameBooking(store.bookings[0], row.bookings[0]) || store.bookings[0].State != row.bookings[0].State {
				t.Fatalf("refused reschedule changed the booking: %+v", store.bookings[0])
			}
		})
	}
}

func TestRescheduleBookingRefusesAnotherAccountsBookingBeforeTheTargetRoom(t *testing.T) {
	otherCancelled := changeFixture(t, "booking-7", "account-2", "room-1", "2026-06-01T10:00:00Z")
	otherCancelled.State = StateCancelled
	store := &fakeStore{
		rooms:    []Room{{ID: "room-1", Capacity: 2, Hours: validHours}},
		bookings: []Booking{otherCancelled},
	}
	service := bookingRig(store, mustParseInstant(t, "2026-06-01T07:30:00Z"))

	_, err := service.RescheduleBooking(context.Background(), accounts.Caller{ID: "account-1"}, "booking-7", "room-9", mustParseInstant(t, "2026-06-01T11:00:00Z"))
	if !errors.Is(err, ErrBookingNotFound) {
		t.Fatalf("RescheduleBooking error = %v, want ErrBookingNotFound", err)
	}
}
