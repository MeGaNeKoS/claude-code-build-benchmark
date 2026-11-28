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

const (
	freedSeatRounds     = 20
	freedSeatRoundLimit = 10 * time.Second
)

func TestCancelRacingABookingLeavesTheFreedSeatWithTheWaiter(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a", "account-c")
	service := newBookingService(fixture.store, bookingTestNow())

	for round := range freedSeatRounds {
		runFreedSeatRound(t, fixture, service, round)
	}
}

func runFreedSeatRound(t *testing.T, fixture testStore, service *booking.Service, round int) {
	t.Helper()
	roomID := fmt.Sprintf("room-round-%02d", round)
	holderID := fmt.Sprintf("booking-holder-%02d", round)
	waiterID := fmt.Sprintf("account-waiter-%02d", round)
	seedAccounts(t, fixture.db, waiterID)
	mustCreateRoom(t, fixture.store, booking.RoomID(roomID), fmt.Sprintf("Meeting %02d", round), 1)
	mustInsertBooking(t, fixture.db, confirmedRowFor(holderID, roomID, "account-a", slotAt(10)))
	mustInsertWaitingEntry(t, fixture.db, waitingEntryAt(fmt.Sprintf("entry-round-%02d", round), roomID, waiterID, slotAt(10), bookingTestNow().Add(-time.Hour)))

	results := callsWithin(t, freedSeatRoundLimit, []func() error{
		func() error {
			_, err := service.CancelBooking(context.Background(), accounts.Caller{ID: "account-a"}, booking.BookingID(holderID))
			return err
		},
		func() error {
			_, err := service.Book(context.Background(), accounts.Caller{ID: "account-c"}, booking.RoomID(roomID), slotAt(10))
			return err
		},
	})

	if results[0] != nil {
		t.Fatalf("round %d cancel error = %v, want nil", round, results[0])
	}
	if !errors.Is(results[1], booking.ErrSlotFull) {
		t.Fatalf("round %d booking error = %v, want ErrSlotFull", round, results[1])
	}
	const confirmedInSlot = `SELECT COUNT(*) FROM bookings WHERE room_id = ? AND start_at = ? AND state = 'confirmed'`
	if count := storedBookingCount(t, fixture.db, confirmedInSlot, roomID, slotAt(10).Unix()); count != 1 {
		t.Fatalf("round %d confirmed bookings in the slot = %d, want 1", round, count)
	}
	if count := storedBookingCount(t, fixture.db, confirmedInSlot+` AND account_id = ?`, roomID, slotAt(10).Unix(), waiterID); count != 1 {
		t.Fatalf("round %d waiter's confirmed bookings in the slot = %d, want 1", round, count)
	}
}
