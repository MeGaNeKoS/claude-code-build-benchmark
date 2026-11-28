package booking

import (
	"context"
	"errors"
	"testing"

	"roombooking/services/accounts"
)

func TestCancelBookingRefusesAndStoresNothing(t *testing.T) {
	rooms := []Room{{ID: "room-1", Capacity: 2, Hours: openEveryDay}}
	ownFuture := changeFixture(t, "booking-7", testCaller.ID, "room-1", "2026-06-01T10:00:00Z")
	otherAccount := changeFixture(t, "booking-7", "account-2", "room-1", "2026-06-01T10:00:00Z")
	cancelled := ownFuture
	cancelled.State = StateCancelled
	started := changeFixture(t, "booking-7", testCaller.ID, "room-1", "2026-06-01T07:30:00Z")
	atNow := changeFixture(t, "booking-7", testCaller.ID, "room-1", "2026-06-01T07:30:00Z")

	rows := []struct {
		name     string
		bookings []Booking
		id       BookingID
		want     error
	}{
		{"another account's booking", []Booking{otherAccount}, "booking-7", ErrBookingNotFound},
		{"unknown id", []Booking{ownFuture}, "booking-9", ErrBookingNotFound},
		{"already cancelled", []Booking{cancelled}, "booking-7", ErrBookingCancelled},
		{"start equal to now", []Booking{atNow}, "booking-7", ErrSlotStarted},
		{"start before now", []Booking{started}, "booking-7", ErrSlotStarted},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			store := &fakeStore{rooms: rooms, bookings: row.bookings}
			service := bookingRig(store, mustParseInstant(t, "2026-06-01T07:30:00Z"))

			_, err := service.CancelBooking(context.Background(), testCaller, row.id)
			if !errors.Is(err, row.want) {
				t.Fatalf("CancelBooking error = %v, want %v", err, row.want)
			}
			if len(store.bookings) != len(row.bookings) || store.bookings[0].State != row.bookings[0].State {
				t.Fatalf("refused cancel changed the store: %+v", store.bookings)
			}
		})
	}
}

func TestCancelBookingRefusesAnotherAccountsBookingWithoutChangingIt(t *testing.T) {
	otherAccount := changeFixture(t, "booking-7", "account-2", "room-1", "2026-06-01T10:00:00Z")
	store := &fakeStore{
		rooms:    []Room{{ID: "room-1", Capacity: 2, Hours: openEveryDay}},
		bookings: []Booking{otherAccount},
	}
	service := bookingRig(store, mustParseInstant(t, "2026-06-01T07:30:00Z"))

	_, err := service.CancelBooking(context.Background(), accounts.Caller{ID: "account-1"}, "booking-7")
	if !errors.Is(err, ErrBookingNotFound) {
		t.Fatalf("CancelBooking error = %v, want ErrBookingNotFound", err)
	}
	if !sameBooking(store.bookings[0], otherAccount) {
		t.Fatalf("refused cancel changed the booking: %+v", store.bookings[0])
	}
}
