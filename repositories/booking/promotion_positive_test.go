package booking

import (
	"context"
	"testing"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

func TestCancelStoresThePromotedBookingAndEndsEveryEntry(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a", "account-b", "account-c")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 1)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 2)
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-holder", "room-1", "account-a", slotAt(10)))
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-elsewhere", "room-2", "account-c", slotAt(10)))
	mustInsertWaitingEntry(t, fixture.db, waitingEntryAt("entry-drop", "room-1", "account-c", slotAt(10), bookingTestNow().Add(-2*time.Hour)))
	mustInsertWaitingEntry(t, fixture.db, waitingForPromotion("entry-1", "account-b", slotAt(10)))
	service := newBookingService(fixture.store, bookingTestNow())

	if _, err := service.CancelBooking(context.Background(), accounts.Caller{ID: "account-a"}, "booking-holder"); err != nil {
		t.Fatalf("CancelBooking: %v", err)
	}

	promoted := readListingsOf(t, fixture.store, "account-b")
	if len(promoted) != 1 || promoted[0].Booking.State != booking.StateConfirmed || !promoted[0].Booking.Start.Equal(slotAt(10)) {
		t.Fatalf("account-b bookings = %+v, want one confirmed booking at 10:00", promoted)
	}
	if got := entryStatesOf(t, fixture.store, "account-b")["entry-1"]; got != booking.EntryPromoted {
		t.Fatalf("entry-1 state = %s, want promoted", got)
	}
	if got := entryStatesOf(t, fixture.store, "account-c")["entry-drop"]; got != booking.EntryDropped {
		t.Fatalf("entry-drop state = %s, want dropped", got)
	}
}

func TestRescheduleStoresThePromotedBookingIntoTheOldSlot(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a", "account-b")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 1)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 2)
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-holder", "room-1", "account-a", slotAt(10)))
	mustInsertWaitingEntry(t, fixture.db, waitingForPromotion("entry-1", "account-b", slotAt(10)))
	service := newBookingService(fixture.store, bookingTestNow())

	if _, err := service.RescheduleBooking(context.Background(), accounts.Caller{ID: "account-a"}, "booking-holder", "room-2", slotAt(11)); err != nil {
		t.Fatalf("RescheduleBooking: %v", err)
	}

	promoted := readListingsOf(t, fixture.store, "account-b")
	if len(promoted) != 1 || promoted[0].Booking.RoomID != "room-1" || !promoted[0].Booking.Start.Equal(slotAt(10)) {
		t.Fatalf("account-b bookings = %+v, want one booking in room-1 at 10:00", promoted)
	}
	if got := entryStatesOf(t, fixture.store, "account-b")["entry-1"]; got != booking.EntryPromoted {
		t.Fatalf("entry-1 state = %s, want promoted", got)
	}
}

func TestReplaceRoomRaisedToThreeSeatsPromotesTwoAtTenAndOneAtEleven(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a", "account-b", "account-c", "account-d", "account-e")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 1)
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-holder", "room-1", "account-a", slotAt(10)))
	mustInsertWaitingEntry(t, fixture.db, waitingForPromotion("entry-1", "account-b", slotAt(10)))
	mustInsertWaitingEntry(t, fixture.db, waitingForPromotion("entry-2", "account-c", slotAt(10)))
	mustInsertWaitingEntry(t, fixture.db, waitingForPromotion("entry-3", "account-d", slotAt(10)))
	mustInsertWaitingEntry(t, fixture.db, waitingForPromotion("entry-4", "account-e", slotAt(11)))
	service := newBookingService(fixture.store, bookingTestNow())
	hours := booking.OpeningHours{time.Monday: {Open: 8, Close: 18}}

	if _, err := service.ReplaceRoom(context.Background(), "room-1", booking.RoomInput{Name: "Meeting", Capacity: 3, Hours: hours}); err != nil {
		t.Fatalf("ReplaceRoom: %v", err)
	}

	wantStates := map[booking.EntryID]booking.EntryState{
		"entry-1": booking.EntryPromoted,
		"entry-2": booking.EntryPromoted,
		"entry-3": booking.EntryWaiting,
		"entry-4": booking.EntryPromoted,
	}
	states := make(map[booking.EntryID]booking.EntryState)
	for _, account := range []accounts.AccountID{"account-b", "account-c", "account-d", "account-e"} {
		for id, state := range entryStatesOf(t, fixture.store, account) {
			states[id] = state
		}
	}
	for id, want := range wantStates {
		if states[id] != want {
			t.Fatalf("%s state = %s, want %s", id, states[id], want)
		}
	}
	if count := storedBookingCount(t, fixture.db, `SELECT COUNT(*) FROM bookings WHERE room_id = ? AND start_at = ? AND state = 'confirmed'`, "room-1", slotAt(10).Unix()); count != 3 {
		t.Fatalf("confirmed bookings at room-1 10:00 = %d, want 3", count)
	}
	if count := storedBookingCount(t, fixture.db, `SELECT COUNT(*) FROM bookings WHERE room_id = ? AND start_at = ? AND state = 'confirmed'`, "room-1", slotAt(11).Unix()); count != 1 {
		t.Fatalf("confirmed bookings at room-1 11:00 = %d, want 1", count)
	}
}

func TestCancelViewLoadsTheVacatedSlotQueueWithHoldersAndOtherWaiting(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a", "account-b", "account-c")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 2)
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-holder", "room-1", "account-a", slotAt(10)))
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-elsewhere", "room-2", "account-b", slotAt(10)))
	mustInsertWaitingEntry(t, fixture.db, waitingEntryAt("entry-first", "room-1", "account-b", slotAt(10), bookingTestNow().Add(-2*time.Hour)))
	mustInsertWaitingEntry(t, fixture.db, waitingEntryAt("entry-second", "room-1", "account-c", slotAt(10), bookingTestNow().Add(-time.Hour)))
	mustInsertWaitingEntry(t, fixture.db, waitingEntryAt("entry-c-other", "room-2", "account-c", slotAt(10), bookingTestNow().Add(-time.Hour)))
	var seen booking.CancelView
	cancel := booking.BookingCancel{
		ID: "booking-holder",
		Decide: func(view booking.CancelView) (booking.CancelOutcome, error) {
			seen = view
			cancelled := view.Current
			cancelled.State = booking.StateCancelled
			return booking.CancelOutcome{Booking: cancelled}, nil
		},
	}

	if _, err := fixture.store.CancelBooking(context.Background(), cancel); err != nil {
		t.Fatalf("CancelBooking: %v", err)
	}

	assertVacatedQueue(t, seen.Vacated)
}

func TestMoveViewLoadsTheVacatedSlotQueueWithHoldersAndOtherWaiting(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a", "account-b", "account-c")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 2)
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-holder", "room-1", "account-a", slotAt(10)))
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-elsewhere", "room-2", "account-b", slotAt(10)))
	mustInsertWaitingEntry(t, fixture.db, waitingEntryAt("entry-first", "room-1", "account-b", slotAt(10), bookingTestNow().Add(-2*time.Hour)))
	mustInsertWaitingEntry(t, fixture.db, waitingEntryAt("entry-second", "room-1", "account-c", slotAt(10), bookingTestNow().Add(-time.Hour)))
	mustInsertWaitingEntry(t, fixture.db, waitingEntryAt("entry-c-other", "room-2", "account-c", slotAt(10), bookingTestNow().Add(-time.Hour)))
	var seen booking.MoveView
	move := booking.BookingMove{
		ID:     "booking-holder",
		RoomID: "room-2",
		Start:  slotAt(11),
		Decide: func(view booking.MoveView) (booking.MoveOutcome, error) {
			seen = view
			moved := view.Current
			moved.RoomID = "room-2"
			moved.Start = slotAt(11)
			return booking.MoveOutcome{Booking: moved}, nil
		},
	}

	if _, err := fixture.store.RescheduleBooking(context.Background(), move); err != nil {
		t.Fatalf("RescheduleBooking: %v", err)
	}

	assertVacatedQueue(t, seen.Vacated)
}

func TestRoomEditViewLoadsTheQueueOfEachSlotWithWaiting(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a", "account-b")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 2)
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-holder", "room-1", "account-a", slotAt(10)))
	mustInsertWaitingEntry(t, fixture.db, waitingEntryAt("entry-first", "room-1", "account-b", slotAt(10), bookingTestNow().Add(-2*time.Hour)))
	mustInsertWaitingEntry(t, fixture.db, waitingEntryAt("entry-b-other", "room-2", "account-b", slotAt(10), bookingTestNow().Add(-time.Hour)))
	var seen booking.RoomEditView
	replace := booking.RoomReplace{
		ID:          "room-1",
		StartsAfter: bookingTestNow(),
		Decide: func(view booking.RoomEditView) (booking.RoomReplaceOutcome, error) {
			seen = view
			return booking.RoomReplaceOutcome{Room: view.Room}, nil
		},
	}

	if _, err := fixture.store.ReplaceRoom(context.Background(), replace); err != nil {
		t.Fatalf("ReplaceRoom: %v", err)
	}

	if len(seen.Queues) != 1 {
		t.Fatalf("queues = %d, want 1 for the slot with waiting", len(seen.Queues))
	}
	queue := seen.Queues[0]
	if queue.Room.ID != "room-1" || !queue.Start.Equal(slotAt(10)) || queue.Confirmed != 1 {
		t.Fatalf("queue = room %s start %v confirmed %d, want room-1 at 10:00 with 1 confirmed", queue.Room.ID, queue.Start, queue.Confirmed)
	}
	if len(queue.Waiting) != 1 || queue.Waiting[0].Entry.ID != "entry-first" || queue.Waiting[0].HoldsHour {
		t.Fatalf("waiting = %+v, want entry-first without the hour", queue.Waiting)
	}
	if others := queue.Waiting[0].OtherWaiting; len(others) != 1 || others[0].ID != "entry-b-other" {
		t.Fatalf("other waiting = %+v, want entry-b-other", others)
	}
}

func assertVacatedQueue(t *testing.T, queue booking.SlotQueue) {
	t.Helper()
	if queue.Room.ID != "room-1" || !queue.Start.Equal(slotAt(10)) {
		t.Fatalf("queue = room %s start %v, want room-1 at 10:00", queue.Room.ID, queue.Start)
	}
	if queue.Confirmed != 0 {
		t.Fatalf("confirmed = %d, want 0 without the vacated booking", queue.Confirmed)
	}
	if len(queue.Waiting) != 2 {
		t.Fatalf("waiting = %d, want 2", len(queue.Waiting))
	}
	first, second := queue.Waiting[0], queue.Waiting[1]
	if first.Entry.ID != "entry-first" || !first.HoldsHour || len(first.OtherWaiting) != 0 {
		t.Fatalf("first = %+v, want entry-first holding the hour with no other waiting", first)
	}
	if second.Entry.ID != "entry-second" || second.HoldsHour {
		t.Fatalf("second = %+v, want entry-second without the hour", second)
	}
	if len(second.OtherWaiting) != 1 || second.OtherWaiting[0].ID != "entry-c-other" {
		t.Fatalf("second other waiting = %+v, want entry-c-other", second.OtherWaiting)
	}
}
