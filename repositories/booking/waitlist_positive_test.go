package booking

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

func TestJoinWaitlistStoresEntryAndPassesItsView(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a", "account-b")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 1)
	mustInsertBooking(t, fixture.db, bookingFixture{
		id: "booking-1", roomID: "room-1", accountID: "account-b", startSeconds: slotAt(10).Unix(), state: "confirmed",
	})
	entry := waitingEntryFor("entry-1", "room-1", "account-a", slotAt(10))
	var recorded booking.JoinView
	join := booking.EntryJoin{
		Entry: entry,
		Decide: func(view booking.JoinView) error {
			recorded = view
			return nil
		},
	}

	if err := fixture.store.JoinWaitlist(context.Background(), join); err != nil {
		t.Fatalf("JoinWaitlist: %v", err)
	}
	if recorded.Slot.Room.ID != "room-1" || recorded.Slot.Confirmed != 1 || recorded.Slot.HolderHasHour || recorded.AlreadyWaiting {
		t.Fatalf("view = %+v, want room-1 with 1 confirmed, holder false, already waiting false", recorded)
	}
	listed, err := fixture.store.EntriesOf(context.Background(), "account-a", slotAt(0), slotAt(23))
	if err != nil {
		t.Fatalf("EntriesOf: %v", err)
	}
	assertListedEntries(t, listed, []booking.EntryListing{{Entry: entry, RoomName: "Meeting"}})
}

func TestJoinWaitlistReportsAnEntryAlreadyWaiting(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 1)
	ctx := context.Background()
	if err := fixture.store.JoinWaitlist(ctx, booking.EntryJoin{
		Entry:  waitingEntryFor("entry-1", "room-1", "account-a", slotAt(10)),
		Decide: func(booking.JoinView) error { return nil },
	}); err != nil {
		t.Fatalf("first JoinWaitlist: %v", err)
	}
	var recorded booking.JoinView
	second := booking.EntryJoin{
		Entry: waitingEntryFor("entry-2", "room-1", "account-a", slotAt(10)),
		Decide: func(view booking.JoinView) error {
			recorded = view
			return errRefusedByRule
		},
	}

	if err := fixture.store.JoinWaitlist(ctx, second); err != errRefusedByRule {
		t.Fatalf("second JoinWaitlist error = %v, want the Decide error", err)
	}
	if !recorded.AlreadyWaiting {
		t.Fatalf("view = %+v, want AlreadyWaiting true", recorded)
	}
}

func TestJoinWaitlistIgnoresAWithdrawnEarlierEntry(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 1)
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-1", roomID: "room-1", accountID: "account-a", state: "withdrawn",
		startSeconds: slotAt(10).Unix(), joinedSeconds: bookingTestNow().Unix(),
		endedSeconds: sql.NullInt64{Int64: bookingTestNow().Unix(), Valid: true},
	})
	var recorded booking.JoinView
	join := booking.EntryJoin{
		Entry: waitingEntryFor("entry-2", "room-1", "account-a", slotAt(10)),
		Decide: func(view booking.JoinView) error {
			recorded = view
			return nil
		},
	}

	if err := fixture.store.JoinWaitlist(context.Background(), join); err != nil {
		t.Fatalf("JoinWaitlist after a withdrawn entry: %v", err)
	}
	if recorded.AlreadyWaiting {
		t.Fatal("view counts a withdrawn entry as waiting")
	}
}

func TestWithdrawEntryEndsTheStoredEntry(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 1)
	ctx := context.Background()
	entry := waitingEntryFor("entry-1", "room-1", "account-a", slotAt(10))
	if err := fixture.store.JoinWaitlist(ctx, booking.EntryJoin{
		Entry:  entry,
		Decide: func(booking.JoinView) error { return nil },
	}); err != nil {
		t.Fatalf("JoinWaitlist: %v", err)
	}
	endedAt := bookingTestNow().Add(time.Hour)
	var recorded booking.WaitingEntry
	withdraw := booking.EntryWithdraw{
		ID: "entry-1",
		Decide: func(current booking.WaitingEntry) (booking.WaitingEntry, error) {
			recorded = current
			current.State = booking.EntryWithdrawn
			current.EndedAt = endedAt
			return current, nil
		},
	}

	withdrawn, err := fixture.store.WithdrawEntry(ctx, withdraw)
	if err != nil {
		t.Fatalf("WithdrawEntry: %v", err)
	}
	assertSameEntry(t, recorded, entry)
	if withdrawn.State != booking.EntryWithdrawn || !withdrawn.EndedAt.Equal(endedAt) {
		t.Fatalf("returned entry = %+v, want withdrawn ended at %v", withdrawn, endedAt)
	}
	listed, err := fixture.store.EntriesOf(ctx, "account-a", slotAt(0), slotAt(23))
	if err != nil {
		t.Fatalf("EntriesOf: %v", err)
	}
	want := entry
	want.State = booking.EntryWithdrawn
	want.EndedAt = endedAt
	assertListedEntries(t, listed, []booking.EntryListing{{Entry: want, RoomName: "Meeting"}})
}

func TestEntriesOfListsOnlyTheAccountsEntriesInRange(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a", "account-b")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 2)
	mustCreateRoom(t, fixture.store, "room-3", "Studio", 2)
	mustSoftDeleteRoom(t, fixture.db, "room-3")
	joined := bookingTestNow()
	ended := sql.NullInt64{Int64: joined.Add(2 * time.Hour).Unix(), Valid: true}
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-room1-10", roomID: "room-1", accountID: "account-a", state: "waiting",
		startSeconds: slotAt(10).Unix(), joinedSeconds: joined.Add(time.Hour).Unix(),
	})
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-room2-10", roomID: "room-2", accountID: "account-a", state: "waiting",
		startSeconds: slotAt(10).Unix(), joinedSeconds: joined.Add(2 * time.Hour).Unix(),
	})
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-room2-11", roomID: "room-2", accountID: "account-a", state: "withdrawn",
		startSeconds: slotAt(11).Unix(), joinedSeconds: joined.Unix(), endedSeconds: ended,
	})
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-room3-12", roomID: "room-3", accountID: "account-a", state: "waiting",
		startSeconds: slotAt(12).Unix(), joinedSeconds: joined.Unix(),
	})
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-next-day", roomID: "room-1", accountID: "account-a", state: "waiting",
		startSeconds: slotAt(10).AddDate(0, 0, 1).Unix(), joinedSeconds: joined.Unix(),
	})
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-other-account", roomID: "room-1", accountID: "account-b", state: "waiting",
		startSeconds: slotAt(10).Unix(), joinedSeconds: joined.Unix(),
	})

	listed, err := fixture.store.EntriesOf(context.Background(), accounts.AccountID("account-a"), slotAt(0), slotAt(23))
	if err != nil {
		t.Fatalf("EntriesOf: %v", err)
	}

	want := []booking.EntryListing{
		{Entry: booking.WaitingEntry{ID: "entry-room1-10", Account: "account-a", RoomID: "room-1", Start: slotAt(10), State: booking.EntryWaiting, JoinedAt: joined.Add(time.Hour)}, RoomName: "Meeting"},
		{Entry: booking.WaitingEntry{ID: "entry-room2-10", Account: "account-a", RoomID: "room-2", Start: slotAt(10), State: booking.EntryWaiting, JoinedAt: joined.Add(2 * time.Hour)}, RoomName: "Lab"},
		{Entry: booking.WaitingEntry{ID: "entry-room2-11", Account: "account-a", RoomID: "room-2", Start: slotAt(11), State: booking.EntryWithdrawn, JoinedAt: joined, EndedAt: joined.Add(2 * time.Hour)}, RoomName: "Lab"},
		{Entry: booking.WaitingEntry{ID: "entry-room3-12", Account: "account-a", RoomID: "room-3", Start: slotAt(12), State: booking.EntryWaiting, JoinedAt: joined}, RoomName: "Studio"},
	}
	assertListedEntries(t, listed, want)
}
