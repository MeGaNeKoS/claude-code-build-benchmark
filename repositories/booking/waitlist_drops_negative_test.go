package booking

import (
	"context"
	"errors"
	"testing"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

func missingEntryDrop() []booking.WaitingEntry {
	return []booking.WaitingEntry{{ID: "entry-missing", State: booking.EntryDropped, EndedAt: bookingTestNow()}}
}

func TestRefusedBookingEndsNoWaitingEntry(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a", "account-b")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 1)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 2)
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-0", "room-1", "account-b", slotAt(10)))
	joined := bookingTestNow()
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-b-10", roomID: "room-2", accountID: "account-a", state: "waiting",
		startSeconds: slotAt(10).Unix(), joinedSeconds: joined.Unix(),
	})
	ctx := context.Background()

	service := newBookingService(fixture.store, bookingTestNow())
	_, err := service.Book(ctx, accounts.Caller{ID: "account-a"}, "room-1", slotAt(10))
	if !errors.Is(err, booking.ErrSlotFull) {
		t.Fatalf("Book error = %v, want ErrSlotFull", err)
	}

	listed, err := fixture.store.EntriesOf(ctx, "account-a", slotAt(0), slotAt(23))
	if err != nil {
		t.Fatalf("EntriesOf: %v", err)
	}
	assertListedEntries(t, listed, []booking.EntryListing{
		{Entry: booking.WaitingEntry{ID: "entry-b-10", Account: "account-a", RoomID: "room-2", Start: slotAt(10), State: booking.EntryWaiting, JoinedAt: joined}, RoomName: "Lab"},
	})
}

func TestBookRollsBackWhenADropCannotBeWritten(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	write := booking.BookingWrite{
		Booking: newBookingFor("booking-1", "room-1", accounts.AccountID("account-a"), slotAt(10)),
		Decide: func(booking.SlotView) ([]booking.WaitingEntry, error) {
			return missingEntryDrop(), nil
		},
	}

	if err := fixture.store.Book(context.Background(), write); err == nil {
		t.Fatal("Book succeeded although the drop named a missing entry")
	}
	if count := storedBookingCount(t, fixture.db, `SELECT COUNT(*) FROM bookings WHERE id = ?`, "booking-1"); count != 0 {
		t.Fatalf("stored bookings for booking-1 = %d, want 0", count)
	}
}

func TestRescheduleRollsBackWhenADropCannotBeWritten(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 2)
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-1", "room-1", "account-a", slotAt(10)))
	move := booking.BookingMove{
		ID:     "booking-1",
		RoomID: "room-2",
		Start:  slotAt(11),
		Decide: func(view booking.MoveView) (booking.MoveOutcome, error) {
			moved := view.Current
			moved.RoomID = "room-2"
			moved.Start = slotAt(11)
			return booking.MoveOutcome{Booking: moved, Dropped: missingEntryDrop()}, nil
		},
	}

	if _, err := fixture.store.RescheduleBooking(context.Background(), move); err == nil {
		t.Fatal("RescheduleBooking succeeded although the drop named a missing entry")
	}
	if count := storedBookingCount(t, fixture.db, `SELECT COUNT(*) FROM bookings WHERE id = ? AND room_id = ? AND start_at = ?`, "booking-1", "room-1", slotAt(10).Unix()); count != 1 {
		t.Fatalf("booking-1 at room-1 10:00 rows = %d, want 1 (unchanged)", count)
	}
}

func TestDeleteRoomRollsBackWhenADropCannotBeWritten(t *testing.T) {
	fixture := openTestStore(t)
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	del := booking.RoomDelete{
		ID:          "room-1",
		StartsAfter: bookingTestNow(),
		DeletedAt:   bookingTestNow(),
		Decide: func(booking.RoomEditView) ([]booking.WaitingEntry, error) {
			return missingEntryDrop(), nil
		},
	}

	if err := fixture.store.DeleteRoom(context.Background(), del); err == nil {
		t.Fatal("DeleteRoom succeeded although the drop named a missing entry")
	}
	if _, err := fixture.store.RoomByID(context.Background(), "room-1"); err != nil {
		t.Fatalf("RoomByID after the rolled back delete: %v, want the room still live", err)
	}
}
