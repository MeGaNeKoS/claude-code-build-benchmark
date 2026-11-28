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

func TestRescheduleBookingDecideErrorWritesNothing(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 2)
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-1", "room-1", "account-a", slotAt(10)))
	move := booking.BookingMove{
		ID:     "booking-1",
		RoomID: "room-2",
		Start:  slotAt(11),
		Decide: func(booking.MoveView) (booking.MoveOutcome, error) {
			return booking.MoveOutcome{}, errRefusedByRule
		},
	}

	_, err := fixture.store.RescheduleBooking(context.Background(), move)
	if !errors.Is(err, errRefusedByRule) {
		t.Fatalf("RescheduleBooking error = %v, want the Decide error unchanged", err)
	}
	if count := storedBookingCount(t, fixture.db, `SELECT COUNT(*) FROM bookings WHERE id = ? AND room_id = ? AND start_at = ?`, "booking-1", "room-1", slotAt(10).Unix()); count != 1 {
		t.Fatalf("booking-1 at room-1 10:00 rows = %d, want 1 (unchanged)", count)
	}
}

func TestRescheduleBookingRefusesUnknownIDWithoutDeciding(t *testing.T) {
	fixture := openTestStore(t)
	decided := false
	move := booking.BookingMove{
		ID:     "booking-missing",
		RoomID: "room-1",
		Start:  slotAt(10),
		Decide: func(booking.MoveView) (booking.MoveOutcome, error) {
			decided = true
			return booking.MoveOutcome{}, nil
		},
	}

	_, err := fixture.store.RescheduleBooking(context.Background(), move)
	if !errors.Is(err, booking.ErrBookingNotFound) {
		t.Fatalf("RescheduleBooking error = %v, want ErrBookingNotFound", err)
	}
	if decided {
		t.Fatal("RescheduleBooking called Decide for an unknown booking")
	}
}

func TestRescheduleBookingReturnsStorageBusyWhileWriteLockIsHeld(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-1", "room-1", "account-a", slotAt(10)))
	holdWriteLock(t, fixture.path)
	decided := false
	move := booking.BookingMove{
		ID:     "booking-1",
		RoomID: "room-1",
		Start:  slotAt(11),
		Decide: func(view booking.MoveView) (booking.MoveOutcome, error) {
			decided = true
			return booking.MoveOutcome{Booking: view.Current}, nil
		},
	}

	results := callsWithin(t, 15*time.Second, []func() error{
		func() error {
			_, err := fixture.store.RescheduleBooking(context.Background(), move)
			return err
		},
	})

	if !errors.Is(results[0], booking.ErrStorageBusy) {
		t.Fatalf("RescheduleBooking error = %v, want ErrStorageBusy", results[0])
	}
	if decided {
		t.Fatal("RescheduleBooking called Decide without the write lock")
	}
}

func TestConcurrentReschedulesIntoLastSeatLetExactlyOneSucceed(t *testing.T) {
	const rounds = 10
	for round := range rounds {
		t.Run(fmt.Sprintf("round %d", round), func(t *testing.T) {
			fixture := openTestStore(t)
			seedAccounts(t, fixture.db, "account-a", "account-b", "account-c")
			mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
			mustCreateRoom(t, fixture.store, "room-2", "Lab", 8)
			mustInsertBooking(t, fixture.db, confirmedRowFor("booking-held", "room-1", "account-c", slotAt(10)))
			mustInsertBooking(t, fixture.db, confirmedRowFor("booking-a", "room-2", "account-a", slotAt(11)))
			mustInsertBooking(t, fixture.db, confirmedRowFor("booking-b", "room-2", "account-b", slotAt(12)))
			service := newBookingService(fixture.store, bookingTestNow())
			ids := []string{"booking-a", "booking-b"}
			accountIDs := []accounts.AccountID{"account-a", "account-b"}
			calls := make([]func() error, len(ids))
			for i := range ids {
				calls[i] = func() error {
					_, err := service.RescheduleBooking(context.Background(), accounts.Caller{ID: accountIDs[i]}, booking.BookingID(ids[i]), "room-1", slotAt(10))
					return err
				}
			}

			results := callsWithin(t, 10*time.Second, calls)

			var moved, full int
			for i, err := range results {
				switch {
				case err == nil:
					moved++
				case errors.Is(err, booking.ErrSlotFull):
					full++
					if count := storedBookingCount(t, fixture.db, `SELECT COUNT(*) FROM bookings WHERE id = ? AND room_id = ?`, ids[i], "room-2"); count != 1 {
						t.Fatalf("refused %s moved: rows at room-2 = %d, want 1", ids[i], count)
					}
				default:
					t.Fatalf("RescheduleBooking error = %v, want nil or ErrSlotFull", err)
				}
			}
			if moved != 1 || full != 1 {
				t.Fatalf("moved %d and full %d, want 1 and 1", moved, full)
			}
			if count := storedBookingCount(t, fixture.db, `SELECT COUNT(*) FROM bookings WHERE room_id = ? AND start_at = ? AND state = 'confirmed'`, "room-1", slotAt(10).Unix()); count != 2 {
				t.Fatalf("confirmed rows at the target = %d, want the capacity 2", count)
			}
		})
	}
}

func TestConcurrentReschedulesToOneHeldHourLetExactlyOneSucceed(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	for _, roomID := range []string{"room-1", "room-2", "room-3", "room-4"} {
		mustCreateRoom(t, fixture.store, booking.RoomID(roomID), roomID, 2)
	}
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-a", "room-1", "account-a", slotAt(9)))
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-b", "room-2", "account-a", slotAt(10)))
	service := newBookingService(fixture.store, bookingTestNow())
	caller := accounts.Caller{ID: "account-a"}
	movers := []struct {
		id       booking.BookingID
		roomID   booking.RoomID
		fromRoom string
		fromHour int
	}{
		{"booking-a", "room-3", "room-1", 9},
		{"booking-b", "room-4", "room-2", 10},
	}
	calls := make([]func() error, len(movers))
	for i, mover := range movers {
		calls[i] = func() error {
			_, err := service.RescheduleBooking(context.Background(), caller, mover.id, mover.roomID, slotAt(11))
			return err
		}
	}

	results := callsWithin(t, 10*time.Second, calls)

	var moved, alreadyBooked int
	for i, err := range results {
		switch {
		case err == nil:
			moved++
		case errors.Is(err, booking.ErrAlreadyBookedThisHour):
			alreadyBooked++
			mover := movers[i]
			if count := storedBookingCount(t, fixture.db, `SELECT COUNT(*) FROM bookings WHERE id = ? AND room_id = ? AND start_at = ?`, string(mover.id), mover.fromRoom, slotAt(mover.fromHour).Unix()); count != 1 {
				t.Fatalf("refused %s moved: unchanged rows = %d, want 1", mover.id, count)
			}
		default:
			t.Fatalf("RescheduleBooking error = %v, want nil or ErrAlreadyBookedThisHour", err)
		}
	}
	if moved != 1 || alreadyBooked != 1 {
		t.Fatalf("moved %d and already booked %d, want 1 and 1", moved, alreadyBooked)
	}
	if count := storedBookingCount(t, fixture.db, `SELECT COUNT(*) FROM bookings WHERE account_id = ? AND start_at = ? AND state = 'confirmed'`, "account-a", slotAt(11).Unix()); count != 1 {
		t.Fatalf("confirmed bookings of account-a at 11:00 = %d, want 1", count)
	}
}
