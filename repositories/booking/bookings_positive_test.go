package booking

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

func TestBookStoresBookingAndPassesSlotView(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a", "account-b")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustInsertBooking(t, fixture.db, bookingFixture{
		id: "booking-1", roomID: "room-1", accountID: "account-a", startSeconds: slotAt(10).Unix(), state: "confirmed",
	})
	var seen booking.SlotView
	write := booking.BookingWrite{
		Booking: newBookingFor("booking-2", "room-1", accounts.AccountID("account-b"), slotAt(10)),
		Decide: func(view booking.SlotView) ([]booking.WaitingEntry, error) {
			seen = view
			return nil, nil
		},
	}

	if err := fixture.store.Book(context.Background(), write); err != nil {
		t.Fatalf("Book: %v", err)
	}
	if seen.Room.ID != "room-1" || seen.Confirmed != 1 || seen.HolderHasHour {
		t.Fatalf("slot view = %+v, want room-1, 1 confirmed, no holder", seen)
	}
	if count := storedBookingCount(t, fixture.db, `SELECT COUNT(*) FROM bookings WHERE id = ?`, "booking-2"); count != 1 {
		t.Fatalf("stored bookings for booking-2 = %d, want 1", count)
	}
}

func TestBookReportsHolderWhenAccountHoldsHourInAnotherRoom(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 2)
	mustInsertBooking(t, fixture.db, bookingFixture{
		id: "booking-1", roomID: "room-1", accountID: "account-a", startSeconds: slotAt(10).Unix(), state: "confirmed",
	})
	var seen booking.SlotView
	write := booking.BookingWrite{
		Booking: newBookingFor("booking-2", "room-2", accounts.AccountID("account-a"), slotAt(10)),
		Decide: func(view booking.SlotView) ([]booking.WaitingEntry, error) {
			seen = view
			return nil, errRefusedByRule
		},
	}

	err := fixture.store.Book(context.Background(), write)
	if err != errRefusedByRule {
		t.Fatalf("Book error = %v, want the Decide error unchanged", err)
	}
	if seen.Room.ID != "room-2" || !seen.HolderHasHour {
		t.Fatalf("slot view = %+v, want room-2 with the holder flag set", seen)
	}
}

func TestBookContendedLastSeatStoresExactlyCapacity(t *testing.T) {
	fixture := openTestStore(t)
	const capacity, callers = 3, 10
	accountIDs := make([]accounts.AccountID, callers)
	for i := range accountIDs {
		accountIDs[i] = accounts.AccountID(fmt.Sprintf("account-%02d", i))
		seedAccounts(t, fixture.db, string(accountIDs[i]))
	}
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", capacity)
	service := newBookingService(fixture.store, bookingTestNow())

	calls := make([]func() error, callers)
	for i, account := range accountIDs {
		calls[i] = func() error {
			_, err := service.Book(context.Background(), accounts.Caller{ID: account}, "room-1", slotAt(10))
			return err
		}
	}
	results := callsWithin(t, 20*time.Second, calls)

	var stored, full int
	for _, err := range results {
		switch {
		case err == nil:
			stored++
		case errors.Is(err, booking.ErrSlotFull):
			full++
		default:
			t.Fatalf("Book error = %v, want nil or ErrSlotFull", err)
		}
	}
	if stored != capacity || full != callers-capacity {
		t.Fatalf("stored %d and full %d, want %d and %d", stored, full, capacity, callers-capacity)
	}
	if count := storedBookingCount(t, fixture.db, `SELECT COUNT(*) FROM bookings WHERE state = 'confirmed'`); count != capacity {
		t.Fatalf("confirmed rows = %d, want %d", count, capacity)
	}
}

func TestBookOneAccountTwoRoomsAtOnceStoresOneBooking(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 2)
	service := newBookingService(fixture.store, bookingTestNow())
	caller := accounts.Caller{ID: "account-a"}

	results := callsWithin(t, 10*time.Second, []func() error{
		func() error {
			_, err := service.Book(context.Background(), caller, "room-1", slotAt(10))
			return err
		},
		func() error {
			_, err := service.Book(context.Background(), caller, "room-2", slotAt(10))
			return err
		},
	})

	var succeeded, alreadyBooked int
	for _, err := range results {
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, booking.ErrAlreadyBookedThisHour):
			alreadyBooked++
		default:
			t.Fatalf("Book error = %v, want nil or ErrAlreadyBookedThisHour", err)
		}
	}
	if succeeded != 1 || alreadyBooked != 1 {
		t.Fatalf("succeeded %d and already booked %d, want 1 and 1", succeeded, alreadyBooked)
	}
}
