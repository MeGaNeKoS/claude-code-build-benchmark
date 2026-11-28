package booking

import (
	"context"
	"errors"
	"testing"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

var errRefusedByRule = errors.New("test: refused by rule")

func TestBookLeavesNoRowWhenDecideRefuses(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-b")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	write := booking.BookingWrite{
		Booking: newBookingFor("booking-1", "room-1", accounts.AccountID("account-b"), slotAt(10)),
		Decide:  func(booking.SlotView) ([]booking.WaitingEntry, error) { return nil, errRefusedByRule },
	}

	if err := fixture.store.Book(context.Background(), write); err != errRefusedByRule {
		t.Fatalf("Book error = %v, want the Decide error unchanged", err)
	}
	if count := storedBookingCount(t, fixture.db, `SELECT COUNT(*) FROM bookings`); count != 0 {
		t.Fatalf("stored bookings = %d, want 0", count)
	}
}

func TestBookRefusesMissingOrDeletedRoomWithoutDeciding(t *testing.T) {
	rooms := []struct {
		label  string
		roomID booking.RoomID
		setup  func(t *testing.T, fixture testStore)
	}{
		{
			label:  "missing room",
			roomID: "room-missing",
			setup:  func(t *testing.T, fixture testStore) {},
		},
		{
			label:  "deleted room",
			roomID: "room-1",
			setup: func(t *testing.T, fixture testStore) {
				mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
				mustSoftDeleteRoom(t, fixture.db, "room-1")
			},
		},
	}
	for _, row := range rooms {
		t.Run(row.label, func(t *testing.T) {
			fixture := openTestStore(t)
			seedAccounts(t, fixture.db, "account-b")
			row.setup(t, fixture)
			decided := false
			write := booking.BookingWrite{
				Booking: newBookingFor("booking-1", row.roomID, accounts.AccountID("account-b"), slotAt(10)),
				Decide: func(booking.SlotView) ([]booking.WaitingEntry, error) {
					decided = true
					return nil, nil
				},
			}

			if err := fixture.store.Book(context.Background(), write); !errors.Is(err, booking.ErrRoomNotFound) {
				t.Fatalf("Book error = %v, want ErrRoomNotFound", err)
			}
			if decided {
				t.Fatal("Book called Decide for a room that is not live")
			}
		})
	}
}

func TestBookMapsSecondHourBookingToAlreadyBooked(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 2)
	mustInsertBooking(t, fixture.db, bookingFixture{
		id: "booking-1", roomID: "room-1", accountID: "account-a", startSeconds: slotAt(10).Unix(), state: "confirmed",
	})
	write := booking.BookingWrite{
		Booking: newBookingFor("booking-2", "room-2", accounts.AccountID("account-a"), slotAt(10)),
		Decide:  func(booking.SlotView) ([]booking.WaitingEntry, error) { return nil, nil },
	}

	if err := fixture.store.Book(context.Background(), write); !errors.Is(err, booking.ErrAlreadyBookedThisHour) {
		t.Fatalf("Book error = %v, want ErrAlreadyBookedThisHour from the unique index", err)
	}
	if count := storedBookingCount(t, fixture.db, `SELECT COUNT(*) FROM bookings WHERE id = ?`, "booking-2"); count != 0 {
		t.Fatalf("stored bookings for booking-2 = %d, want 0", count)
	}
}

func TestBookReturnsStorageBusyWhileWriteLockIsHeld(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-b")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	holdWriteLock(t, fixture.path)
	decided := false
	write := booking.BookingWrite{
		Booking: newBookingFor("booking-1", "room-1", accounts.AccountID("account-b"), slotAt(10)),
		Decide: func(booking.SlotView) ([]booking.WaitingEntry, error) {
			decided = true
			return nil, nil
		},
	}

	results := callsWithin(t, 15*time.Second, []func() error{
		func() error { return fixture.store.Book(context.Background(), write) },
	})

	if !errors.Is(results[0], booking.ErrStorageBusy) {
		t.Fatalf("Book error = %v, want ErrStorageBusy", results[0])
	}
	if decided {
		t.Fatal("Book called Decide without the write lock")
	}
}

func TestCreateRoomMapsDuplicateLiveNameToNameTaken(t *testing.T) {
	fixture := openTestStore(t)
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)

	err := fixture.store.CreateRoom(context.Background(), testRoom("room-2", "MEETING"))
	if !errors.Is(err, booking.ErrRoomNameTaken) {
		t.Fatalf("CreateRoom error = %v, want ErrRoomNameTaken", err)
	}
}
