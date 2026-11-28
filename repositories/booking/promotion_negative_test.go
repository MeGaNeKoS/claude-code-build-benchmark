package booking

import (
	"context"
	"errors"
	"testing"

	"roombooking/services/booking"
)

type freeingPath struct {
	name         string
	free         func(store *Store, promotion booking.Promotion) error
	assertUndone func(t *testing.T, fixture testStore)
}

func TestFreeingWriteRollsBackEverythingWhenAnEndedEntryIsMissing(t *testing.T) {
	missingEnd := []booking.WaitingEntry{
		{ID: "entry-1", State: booking.EntryPromoted},
		{ID: "entry-missing", State: booking.EntryPromoted},
	}
	promoted := newBookingFor("booking-promoted", "room-1", "account-b", slotAt(10))
	promotion := booking.Promotion{Bookings: []booking.Booking{promoted}, Ended: missingEnd}

	for _, path := range []freeingPath{
		{
			name: "cancel",
			free: func(store *Store, promotion booking.Promotion) error {
				_, err := store.CancelBooking(context.Background(), booking.BookingCancel{
					ID: "booking-holder",
					Decide: func(view booking.CancelView) (booking.CancelOutcome, error) {
						cancelled := view.Current
						cancelled.State = booking.StateCancelled
						return booking.CancelOutcome{Booking: cancelled, Promotion: promotion}, nil
					},
				})
				return err
			},
			assertUndone: assertHolderUnchanged,
		},
		{
			name: "reschedule away",
			free: func(store *Store, promotion booking.Promotion) error {
				_, err := store.RescheduleBooking(context.Background(), booking.BookingMove{
					ID:     "booking-holder",
					RoomID: "room-2",
					Start:  slotAt(11),
					Decide: func(view booking.MoveView) (booking.MoveOutcome, error) {
						moved := view.Current
						moved.RoomID = "room-2"
						moved.Start = slotAt(11)
						return booking.MoveOutcome{Booking: moved, Promotion: promotion}, nil
					},
				})
				return err
			},
			assertUndone: assertHolderUnchanged,
		},
		{
			name: "capacity raise",
			free: func(store *Store, promotion booking.Promotion) error {
				_, err := store.ReplaceRoom(context.Background(), booking.RoomReplace{
					ID:          "room-1",
					StartsAfter: bookingTestNow(),
					Decide: func(view booking.RoomEditView) (booking.RoomReplaceOutcome, error) {
						raised := view.Room
						raised.Capacity = 2
						return booking.RoomReplaceOutcome{Room: raised, Promotion: promotion}, nil
					},
				})
				return err
			},
			assertUndone: assertCapacityUnchanged,
		},
	} {
		t.Run(path.name, func(t *testing.T) {
			fixture := openTestStore(t)
			seedAccounts(t, fixture.db, "account-a", "account-b")
			mustCreateRoom(t, fixture.store, "room-1", "Meeting", 1)
			mustCreateRoom(t, fixture.store, "room-2", "Lab", 2)
			mustInsertBooking(t, fixture.db, confirmedRowFor("booking-holder", "room-1", "account-a", slotAt(10)))
			mustInsertWaitingEntry(t, fixture.db, waitingForPromotion("entry-1", "account-b", slotAt(10)))

			err := path.free(fixture.store, promotion)
			if !errors.Is(err, booking.ErrEntryNotFound) {
				t.Fatalf("%s error = %v, want ErrEntryNotFound", path.name, err)
			}
			if count := storedBookingCount(t, fixture.db, `SELECT COUNT(*) FROM bookings WHERE id = ?`, "booking-promoted"); count != 0 {
				t.Fatalf("promoted booking rows = %d, want none after rollback", count)
			}
			if got := entryStatesOf(t, fixture.store, "account-b")["entry-1"]; got != booking.EntryWaiting {
				t.Fatalf("entry-1 state = %s, want waiting after rollback", got)
			}
			path.assertUndone(t, fixture)
		})
	}
}

func assertHolderUnchanged(t *testing.T, fixture testStore) {
	t.Helper()
	holder := readListingsOf(t, fixture.store, "account-a")[0].Booking
	if holder.State != booking.StateConfirmed || holder.RoomID != "room-1" || !holder.Start.Equal(slotAt(10)) {
		t.Fatalf("holder = %+v, want confirmed in room-1 at 10:00 after rollback", holder)
	}
}

func assertCapacityUnchanged(t *testing.T, fixture testStore) {
	t.Helper()
	var capacity int
	if err := fixture.db.QueryRowContext(context.Background(), `SELECT capacity FROM rooms WHERE id = ?`, "room-1").Scan(&capacity); err != nil {
		t.Fatalf("read room-1 capacity: %v", err)
	}
	if capacity != 1 {
		t.Fatalf("room-1 capacity = %d, want 1 after rollback", capacity)
	}
	assertHolderUnchanged(t, fixture)
}
