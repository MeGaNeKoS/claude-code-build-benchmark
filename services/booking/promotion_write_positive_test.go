package booking

import (
	"context"
	"testing"
)

func TestCancelPromotesTheFirstEligibleWaiterIntoTheFreedSeat(t *testing.T) {
	store := promotionStore(
		[]Booking{
			confirmedFixture("b-holder", "account-1", "room-1", juneAt(2, 10)),
			confirmedFixture("b-elsewhere", "account-2", "room-2", juneAt(2, 10)),
		},
		[]WaitingEntry{
			waitingFixture("entry-first", "account-2", "room-1", juneAt(2, 10), 9),
			waitingFixture("entry-second", "account-3", "room-1", juneAt(2, 10), 10),
		},
	)
	service := bookingRig(store, juneAt(0, 12))

	if _, err := service.CancelBooking(context.Background(), promotionCaller, "b-holder"); err != nil {
		t.Fatalf("CancelBooking: %v", err)
	}

	if got := entryStateOf(t, store, "entry-first"); got != EntryDropped {
		t.Fatalf("first entry state = %s, want dropped", got)
	}
	if got := entryStateOf(t, store, "entry-second"); got != EntryPromoted {
		t.Fatalf("second entry state = %s, want promoted", got)
	}
	promoted := confirmedFor(t, store, "account-3", "room-1", juneAt(2, 10))
	if !promoted.CreatedAt.Equal(juneAt(0, 12)) {
		t.Fatalf("promoted booking created at %v, want the cancel instant", promoted.CreatedAt)
	}
}

func TestRescheduleMovesTheHolderAndPromotesTheWaiterIntoTheOldSlot(t *testing.T) {
	store := promotionStore(
		[]Booking{confirmedFixture("b-holder", "account-1", "room-1", juneAt(2, 10))},
		[]WaitingEntry{waitingFixture("entry-wait", "account-2", "room-1", juneAt(2, 10), 9)},
	)
	service := bookingRig(store, juneAt(0, 12))

	if _, err := service.RescheduleBooking(context.Background(), promotionCaller, "b-holder", "room-2", juneAt(2, 11)); err != nil {
		t.Fatalf("RescheduleBooking: %v", err)
	}

	if got := entryStateOf(t, store, "entry-wait"); got != EntryPromoted {
		t.Fatalf("waiting entry state = %s, want promoted", got)
	}
	confirmedFor(t, store, "account-2", "room-1", juneAt(2, 10))
	confirmedFor(t, store, "account-1", "room-2", juneAt(2, 11))
}

func TestReplaceRoomRaisedCapacityPromotesEachSlotInJoinOrder(t *testing.T) {
	store := promotionStore(
		[]Booking{confirmedFixture("b-holder", "account-1", "room-1", juneAt(2, 10))},
		[]WaitingEntry{
			waitingFixture("entry-ten-a", "account-2", "room-1", juneAt(2, 10), 9),
			waitingFixture("entry-ten-b", "account-3", "room-1", juneAt(2, 10), 10),
			waitingFixture("entry-ten-c", "account-4", "room-1", juneAt(2, 10), 11),
			waitingFixture("entry-eleven", "account-5", "room-1", juneAt(2, 11), 9),
		},
	)
	service := bookingRig(store, juneAt(0, 12))

	if _, err := service.ReplaceRoom(context.Background(), "room-1", roomInput("Blue", 3, openEveryDay)); err != nil {
		t.Fatalf("ReplaceRoom: %v", err)
	}

	wantStates := map[EntryID]EntryState{
		"entry-ten-a":  EntryPromoted,
		"entry-ten-b":  EntryPromoted,
		"entry-ten-c":  EntryWaiting,
		"entry-eleven": EntryPromoted,
	}
	for id, want := range wantStates {
		if got := entryStateOf(t, store, id); got != want {
			t.Fatalf("%s state = %s, want %s", id, got, want)
		}
	}
	confirmedFor(t, store, "account-2", "room-1", juneAt(2, 10))
	confirmedFor(t, store, "account-3", "room-1", juneAt(2, 10))
	confirmedFor(t, store, "account-5", "room-1", juneAt(2, 11))
}
