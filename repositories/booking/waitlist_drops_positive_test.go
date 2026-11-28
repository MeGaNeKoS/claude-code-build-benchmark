package booking

import (
	"context"
	"testing"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

func assertWaitingIDs(t *testing.T, got []booking.WaitingEntry, want ...booking.EntryID) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("view holds %d waiting entries, want %d: %+v", len(got), len(want), got)
	}
	for index, entry := range got {
		if entry.ID != want[index] {
			t.Fatalf("waiting entry %d is %s, want %s", index, entry.ID, want[index])
		}
	}
}

func TestBookDropsTheHoldersWaitingEntriesAtThatHour(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a", "account-b")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 2)
	mustCreateRoom(t, fixture.store, "room-3", "Studio", 2)
	joined := bookingTestNow()
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-b-10", roomID: "room-2", accountID: "account-a", state: "waiting",
		startSeconds: slotAt(10).Unix(), joinedSeconds: joined.Unix(),
	})
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-c-10", roomID: "room-3", accountID: "account-a", state: "waiting",
		startSeconds: slotAt(10).Unix(), joinedSeconds: joined.Add(time.Hour).Unix(),
	})
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-b-11", roomID: "room-2", accountID: "account-a", state: "waiting",
		startSeconds: slotAt(11).Unix(), joinedSeconds: joined.Unix(),
	})
	ctx := context.Background()

	service := newBookingService(fixture.store, bookingTestNow())
	if _, err := service.Book(ctx, accounts.Caller{ID: "account-a"}, "room-1", slotAt(10)); err != nil {
		t.Fatalf("Book: %v", err)
	}

	listed, err := fixture.store.EntriesOf(ctx, "account-a", slotAt(0), slotAt(23))
	if err != nil {
		t.Fatalf("EntriesOf: %v", err)
	}
	assertListedEntries(t, listed, []booking.EntryListing{
		{Entry: booking.WaitingEntry{ID: "entry-b-10", Account: "account-a", RoomID: "room-2", Start: slotAt(10), State: booking.EntryDropped, JoinedAt: joined, EndedAt: bookingTestNow()}, RoomName: "Lab"},
		{Entry: booking.WaitingEntry{ID: "entry-c-10", Account: "account-a", RoomID: "room-3", Start: slotAt(10), State: booking.EntryDropped, JoinedAt: joined.Add(time.Hour), EndedAt: bookingTestNow()}, RoomName: "Studio"},
		{Entry: booking.WaitingEntry{ID: "entry-b-11", Account: "account-a", RoomID: "room-2", Start: slotAt(11), State: booking.EntryWaiting, JoinedAt: joined}, RoomName: "Lab"},
	})
}

func TestBookHandsDecideTheHoldersWaitingEntriesAtThatHour(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a", "account-b")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 2)
	joined := bookingTestNow()
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-a-10", roomID: "room-2", accountID: "account-a", state: "waiting",
		startSeconds: slotAt(10).Unix(), joinedSeconds: joined.Unix(),
	})
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-a-11", roomID: "room-2", accountID: "account-a", state: "waiting",
		startSeconds: slotAt(11).Unix(), joinedSeconds: joined.Unix(),
	})
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-b-10", roomID: "room-2", accountID: "account-b", state: "waiting",
		startSeconds: slotAt(10).Unix(), joinedSeconds: joined.Unix(),
	})
	var seen booking.SlotView
	write := booking.BookingWrite{
		Booking: newBookingFor("booking-1", "room-1", accounts.AccountID("account-a"), slotAt(10)),
		Decide: func(view booking.SlotView) ([]booking.WaitingEntry, error) {
			seen = view
			return nil, nil
		},
	}

	if err := fixture.store.Book(context.Background(), write); err != nil {
		t.Fatalf("Book: %v", err)
	}
	assertWaitingIDs(t, seen.HolderWaiting, "entry-a-10")
}

func TestRescheduleDropsTheHoldersWaitingEntriesAtTheTargetHour(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 2)
	mustCreateRoom(t, fixture.store, "room-3", "Studio", 2)
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-1", "room-1", "account-a", slotAt(10)))
	joined := bookingTestNow()
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-c-10", roomID: "room-3", accountID: "account-a", state: "waiting",
		startSeconds: slotAt(10).Unix(), joinedSeconds: joined.Unix(),
	})
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-b-11", roomID: "room-2", accountID: "account-a", state: "waiting",
		startSeconds: slotAt(11).Unix(), joinedSeconds: joined.Unix(),
	})
	ctx := context.Background()

	service := newBookingService(fixture.store, bookingTestNow())
	if _, err := service.RescheduleBooking(ctx, accounts.Caller{ID: "account-a"}, "booking-1", "room-1", slotAt(11)); err != nil {
		t.Fatalf("RescheduleBooking: %v", err)
	}

	listed, err := fixture.store.EntriesOf(ctx, "account-a", slotAt(0), slotAt(23))
	if err != nil {
		t.Fatalf("EntriesOf: %v", err)
	}
	assertListedEntries(t, listed, []booking.EntryListing{
		{Entry: booking.WaitingEntry{ID: "entry-c-10", Account: "account-a", RoomID: "room-3", Start: slotAt(10), State: booking.EntryWaiting, JoinedAt: joined}, RoomName: "Studio"},
		{Entry: booking.WaitingEntry{ID: "entry-b-11", Account: "account-a", RoomID: "room-2", Start: slotAt(11), State: booking.EntryDropped, JoinedAt: joined, EndedAt: bookingTestNow()}, RoomName: "Lab"},
	})
}

func TestRescheduleHandsDecideTheTargetHoldersWaitingEntries(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 2)
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-1", "room-1", "account-a", slotAt(10)))
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-a-11", roomID: "room-2", accountID: "account-a", state: "waiting",
		startSeconds: slotAt(11).Unix(), joinedSeconds: bookingTestNow().Unix(),
	})
	var seen *booking.SlotView
	move := booking.BookingMove{
		ID:     "booking-1",
		RoomID: "room-2",
		Start:  slotAt(11),
		Decide: func(view booking.MoveView) (booking.MoveOutcome, error) {
			seen = view.Target
			moved := view.Current
			moved.RoomID = "room-2"
			moved.Start = slotAt(11)
			return booking.MoveOutcome{Booking: moved}, nil
		},
	}

	if _, err := fixture.store.RescheduleBooking(context.Background(), move); err != nil {
		t.Fatalf("RescheduleBooking: %v", err)
	}
	if seen == nil {
		t.Fatal("Decide saw a nil target for a live room")
	}
	assertWaitingIDs(t, seen.HolderWaiting, "entry-a-11")
}

func TestDeleteRoomDropsEveryWaitingEntryOfTheRoomAndKeepsEndedOnes(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 2)
	joined := bookingTestNow()
	withdrawnEnd := joined.Add(time.Minute)
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-wait-10", roomID: "room-1", accountID: "account-a", state: "waiting",
		startSeconds: slotAt(10).Unix(), joinedSeconds: joined.Unix(),
	})
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-started", roomID: "room-1", accountID: "account-a", state: "waiting",
		startSeconds: joined.Add(-time.Hour).Unix(), joinedSeconds: joined.Unix(),
	})
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-withdrawn", roomID: "room-1", accountID: "account-a", state: "withdrawn",
		startSeconds: slotAt(12).Unix(), joinedSeconds: joined.Unix(), endedSeconds: nullSeconds(withdrawnEnd.Unix()),
	})
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-other-room", roomID: "room-2", accountID: "account-a", state: "waiting",
		startSeconds: slotAt(10).Unix(), joinedSeconds: joined.Add(time.Hour).Unix(),
	})
	ctx := context.Background()

	service := newBookingService(fixture.store, bookingTestNow())
	if err := service.DeleteRoom(ctx, "room-1"); err != nil {
		t.Fatalf("DeleteRoom: %v", err)
	}

	listed, err := fixture.store.EntriesOf(ctx, "account-a", joined.Add(-2*time.Hour), slotAt(23).Add(time.Hour))
	if err != nil {
		t.Fatalf("EntriesOf: %v", err)
	}
	assertListedEntries(t, listed, []booking.EntryListing{
		{Entry: booking.WaitingEntry{ID: "entry-started", Account: "account-a", RoomID: "room-1", Start: joined.Add(-time.Hour), State: booking.EntryDropped, JoinedAt: joined, EndedAt: bookingTestNow()}, RoomName: "Meeting"},
		{Entry: booking.WaitingEntry{ID: "entry-wait-10", Account: "account-a", RoomID: "room-1", Start: slotAt(10), State: booking.EntryDropped, JoinedAt: joined, EndedAt: bookingTestNow()}, RoomName: "Meeting"},
		{Entry: booking.WaitingEntry{ID: "entry-other-room", Account: "account-a", RoomID: "room-2", Start: slotAt(10), State: booking.EntryWaiting, JoinedAt: joined.Add(time.Hour)}, RoomName: "Lab"},
		{Entry: booking.WaitingEntry{ID: "entry-withdrawn", Account: "account-a", RoomID: "room-1", Start: slotAt(12), State: booking.EntryWithdrawn, JoinedAt: joined, EndedAt: withdrawnEnd}, RoomName: "Meeting"},
	})
}

func TestDeleteRoomHandsDecideTheRoomsWaitingEntries(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-wait-10", roomID: "room-1", accountID: "account-a", state: "waiting",
		startSeconds: slotAt(10).Unix(), joinedSeconds: bookingTestNow().Unix(),
	})
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-withdrawn", roomID: "room-1", accountID: "account-a", state: "withdrawn",
		startSeconds: slotAt(11).Unix(), joinedSeconds: bookingTestNow().Unix(), endedSeconds: nullSeconds(bookingTestNow().Unix()),
	})
	var seen booking.RoomEditView
	del := booking.RoomDelete{
		ID:          "room-1",
		StartsAfter: bookingTestNow(),
		DeletedAt:   bookingTestNow(),
		Decide: func(view booking.RoomEditView) ([]booking.WaitingEntry, error) {
			seen = view
			return nil, nil
		},
	}

	if err := fixture.store.DeleteRoom(context.Background(), del); err != nil {
		t.Fatalf("DeleteRoom: %v", err)
	}
	assertWaitingIDs(t, seen.Waiting, "entry-wait-10")
}
