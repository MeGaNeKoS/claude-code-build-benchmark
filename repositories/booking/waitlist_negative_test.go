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

func TestJoinWaitlistLeavesNoRowWhenDecideRefuses(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 1)
	join := booking.EntryJoin{
		Entry:  waitingEntryFor("entry-1", "room-1", "account-a", slotAt(10)),
		Decide: func(booking.JoinView) error { return errRefusedByRule },
	}

	if err := fixture.store.JoinWaitlist(context.Background(), join); err != errRefusedByRule {
		t.Fatalf("JoinWaitlist error = %v, want the Decide error unchanged", err)
	}
	if count := storedEntryCount(t, fixture.db, `SELECT COUNT(*) FROM waiting_entries`); count != 0 {
		t.Fatalf("stored entries = %d, want 0", count)
	}
}

func TestJoinWaitlistRefusesMissingOrDeletedRoomWithoutDeciding(t *testing.T) {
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
				mustCreateRoom(t, fixture.store, "room-1", "Meeting", 1)
				mustSoftDeleteRoom(t, fixture.db, "room-1")
			},
		},
	}
	for _, row := range rooms {
		t.Run(row.label, func(t *testing.T) {
			fixture := openTestStore(t)
			seedAccounts(t, fixture.db, "account-a")
			row.setup(t, fixture)
			decided := false
			join := booking.EntryJoin{
				Entry: waitingEntryFor("entry-1", row.roomID, "account-a", slotAt(10)),
				Decide: func(booking.JoinView) error {
					decided = true
					return nil
				},
			}

			if err := fixture.store.JoinWaitlist(context.Background(), join); !errors.Is(err, booking.ErrRoomNotFound) {
				t.Fatalf("JoinWaitlist error = %v, want ErrRoomNotFound", err)
			}
			if decided {
				t.Fatal("JoinWaitlist called Decide for a room that is not live")
			}
		})
	}
}

func TestJoinWaitlistMapsSecondWaitingEntryToAlreadyWaiting(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 1)
	ctx := context.Background()
	accept := func(booking.JoinView) error { return nil }
	if err := fixture.store.JoinWaitlist(ctx, booking.EntryJoin{
		Entry:  waitingEntryFor("entry-1", "room-1", "account-a", slotAt(10)),
		Decide: accept,
	}); err != nil {
		t.Fatalf("first JoinWaitlist: %v", err)
	}

	err := fixture.store.JoinWaitlist(ctx, booking.EntryJoin{
		Entry:  waitingEntryFor("entry-2", "room-1", "account-a", slotAt(10)),
		Decide: accept,
	})

	if !errors.Is(err, booking.ErrAlreadyWaiting) {
		t.Fatalf("second JoinWaitlist error = %v, want ErrAlreadyWaiting from the unique index", err)
	}
	if count := storedEntryCount(t, fixture.db, `SELECT COUNT(*) FROM waiting_entries WHERE id = ?`, "entry-2"); count != 0 {
		t.Fatalf("stored entry-2 rows = %d, want 0", count)
	}
}

func TestWithdrawEntryRefusesUnknownIDWithoutDeciding(t *testing.T) {
	fixture := openTestStore(t)
	decided := false
	withdraw := booking.EntryWithdraw{
		ID: "entry-missing",
		Decide: func(booking.WaitingEntry) (booking.WaitingEntry, error) {
			decided = true
			return booking.WaitingEntry{}, nil
		},
	}

	if _, err := fixture.store.WithdrawEntry(context.Background(), withdraw); !errors.Is(err, booking.ErrEntryNotFound) {
		t.Fatalf("WithdrawEntry error = %v, want ErrEntryNotFound", err)
	}
	if decided {
		t.Fatal("WithdrawEntry called Decide for an unknown entry")
	}
}

func TestWithdrawEntryKeepsTheEntryWaitingWhenDecideRefuses(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 1)
	ctx := context.Background()
	if err := fixture.store.JoinWaitlist(ctx, booking.EntryJoin{
		Entry:  waitingEntryFor("entry-1", "room-1", "account-a", slotAt(10)),
		Decide: func(booking.JoinView) error { return nil },
	}); err != nil {
		t.Fatalf("JoinWaitlist: %v", err)
	}
	withdraw := booking.EntryWithdraw{
		ID: "entry-1",
		Decide: func(booking.WaitingEntry) (booking.WaitingEntry, error) {
			return booking.WaitingEntry{}, errRefusedByRule
		},
	}

	if _, err := fixture.store.WithdrawEntry(ctx, withdraw); err != errRefusedByRule {
		t.Fatalf("WithdrawEntry error = %v, want the Decide error unchanged", err)
	}
	listed, err := fixture.store.EntriesOf(ctx, accounts.AccountID("account-a"), slotAt(0), slotAt(23))
	if err != nil {
		t.Fatalf("EntriesOf: %v", err)
	}
	if len(listed) != 1 || listed[0].Entry.State != booking.EntryWaiting || !listed[0].Entry.EndedAt.IsZero() {
		t.Fatalf("listed = %+v, want one entry still waiting and not ended", listed)
	}
}

func TestJoinWaitlistReturnsStorageBusyWhileWriteLockIsHeld(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 1)
	holdWriteLock(t, fixture.path)
	decided := false
	join := booking.EntryJoin{
		Entry: waitingEntryFor("entry-1", "room-1", "account-a", slotAt(10)),
		Decide: func(booking.JoinView) error {
			decided = true
			return nil
		},
	}

	results := callsWithin(t, 15*time.Second, []func() error{
		func() error { return fixture.store.JoinWaitlist(context.Background(), join) },
	})

	if !errors.Is(results[0], booking.ErrStorageBusy) {
		t.Fatalf("JoinWaitlist error = %v, want ErrStorageBusy", results[0])
	}
	if decided {
		t.Fatal("JoinWaitlist called Decide without the write lock")
	}
}

func TestWithdrawEntryReturnsStorageBusyWhileWriteLockIsHeld(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 1)
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-1", roomID: "room-1", accountID: "account-a", state: "waiting",
		startSeconds: slotAt(10).Unix(), joinedSeconds: bookingTestNow().Unix(),
	})
	holdWriteLock(t, fixture.path)
	decided := false
	withdraw := booking.EntryWithdraw{
		ID: "entry-1",
		Decide: func(current booking.WaitingEntry) (booking.WaitingEntry, error) {
			decided = true
			return current, nil
		},
	}

	results := callsWithin(t, 15*time.Second, []func() error{
		func() error {
			_, err := fixture.store.WithdrawEntry(context.Background(), withdraw)
			return err
		},
	})

	if !errors.Is(results[0], booking.ErrStorageBusy) {
		t.Fatalf("WithdrawEntry error = %v, want ErrStorageBusy", results[0])
	}
	if decided {
		t.Fatal("WithdrawEntry called Decide without the write lock")
	}
}

func TestConcurrentJoinsByOnePersonForOneSlotLetExactlyOneSucceed(t *testing.T) {
	const rounds = 10
	for round := range rounds {
		t.Run(fmt.Sprintf("round %d", round), func(t *testing.T) {
			fixture := openTestStore(t)
			seedAccounts(t, fixture.db, "account-a", "account-b")
			mustCreateRoom(t, fixture.store, "room-1", "Meeting", 1)
			mustInsertBooking(t, fixture.db, bookingFixture{
				id: "booking-held", roomID: "room-1", accountID: "account-b", startSeconds: slotAt(10).Unix(), state: "confirmed",
			})
			service := newBookingService(fixture.store, bookingTestNow())
			caller := accounts.Caller{ID: "account-a"}
			calls := make([]func() error, 2)
			for i := range calls {
				calls[i] = func() error {
					_, err := service.JoinWaitlist(context.Background(), caller, "room-1", slotAt(10))
					return err
				}
			}

			results := callsWithin(t, 10*time.Second, calls)

			var succeeded, alreadyWaiting int
			for _, err := range results {
				switch {
				case err == nil:
					succeeded++
				case errors.Is(err, booking.ErrAlreadyWaiting):
					alreadyWaiting++
				default:
					t.Fatalf("JoinWaitlist error = %v, want nil or ErrAlreadyWaiting", err)
				}
			}
			if succeeded != 1 || alreadyWaiting != 1 {
				t.Fatalf("succeeded = %d, already waiting = %d, want 1 and 1", succeeded, alreadyWaiting)
			}
			if count := storedEntryCount(t, fixture.db, `SELECT COUNT(*) FROM waiting_entries WHERE account_id = ?`, "account-a"); count != 1 {
				t.Fatalf("stored entries = %d, want 1", count)
			}
		})
	}
}
