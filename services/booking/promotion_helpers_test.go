package booking

import (
	"fmt"
	"testing"

	"roombooking/services/accounts"
)

var promotionStart = juneAt(2, 10)

var promotionNow = juneAt(0, 12)

const promotionRoomA RoomID = "room-a"

const promotionRoomB RoomID = "room-b"

type endedWant struct {
	id    EntryID
	state EntryState
}

func promotionSlot(room Room, confirmed int, waiting ...QueuedEntry) SlotQueue {
	return SlotQueue{Room: room, Start: promotionStart, Confirmed: confirmed, Waiting: waiting}
}

func queuedAt(id EntryID, account accounts.AccountID, room RoomID, joinedHour int, holdsHour bool, others ...WaitingEntry) QueuedEntry {
	return QueuedEntry{
		Entry:        waitingEntryAt(id, account, room, joinedHour),
		HoldsHour:    holdsHour,
		OtherWaiting: others,
	}
}

func waitingEntryAt(id EntryID, account accounts.AccountID, room RoomID, joinedHour int) WaitingEntry {
	return WaitingEntry{
		ID:       id,
		Account:  account,
		RoomID:   room,
		Start:    promotionStart,
		State:    EntryWaiting,
		JoinedAt: juneAt(0, joinedHour),
	}
}

func sequentialIDs() func() string {
	issued := 0
	return func() string {
		issued++
		return fmt.Sprintf("promo-%d", issued)
	}
}

func assertPromotion(t *testing.T, got Promotion, wantAccounts []accounts.AccountID, wantEnded []endedWant) {
	t.Helper()
	if len(got.Bookings) != len(wantAccounts) {
		t.Fatalf("promoted %d bookings, want %d: %+v", len(got.Bookings), len(wantAccounts), got.Bookings)
	}
	for index, created := range got.Bookings {
		want := Booking{
			ID:        BookingID(fmt.Sprintf("promo-%d", index+1)),
			Account:   wantAccounts[index],
			RoomID:    promotionRoomA,
			Start:     promotionStart,
			State:     StateConfirmed,
			CreatedAt: promotionNow,
		}
		if !sameBooking(created, want) {
			t.Fatalf("booking %d = %+v, want %+v", index, created, want)
		}
	}
	if len(got.Ended) != len(wantEnded) {
		t.Fatalf("ended %d entries, want %d: %+v", len(got.Ended), len(wantEnded), got.Ended)
	}
	for index, ended := range got.Ended {
		if ended.ID != wantEnded[index].id || ended.State != wantEnded[index].state {
			t.Fatalf("ended %d = %s %s, want %s %s", index, ended.ID, ended.State, wantEnded[index].id, wantEnded[index].state)
		}
		if ended.State != EntryWaiting && !ended.EndedAt.Equal(promotionNow) {
			t.Fatalf("ended %s at %v, want %v", ended.ID, ended.EndedAt, promotionNow)
		}
	}
}

func runPromotion(request promotionRequest) (Promotion, error) {
	request.clock = promotionClock{at: promotionNow, newID: sequentialIDs()}
	return promote(request)
}
