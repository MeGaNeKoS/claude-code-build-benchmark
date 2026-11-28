package booking

import (
	"context"
	"testing"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

func TestConfirmedBookingsInRoomLeavesOutCancelledOutOfRangeAndOtherRooms(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a", "account-b")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 4)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 4)
	mustInsertBooking(t, fixture.db, bookingFixture{id: "booking-1", roomID: "room-1", accountID: "account-a", startSeconds: slotAt(9).Unix(), state: "confirmed", createdSeconds: 10})
	mustInsertBooking(t, fixture.db, bookingFixture{id: "booking-2", roomID: "room-1", accountID: "account-a", startSeconds: slotAt(10).Unix(), state: "cancelled", createdSeconds: 20, cancelledSeconds: nullSeconds(30)})
	mustInsertBooking(t, fixture.db, bookingFixture{id: "booking-3", roomID: "room-1", accountID: "account-b", startSeconds: slotAt(11).Unix(), state: "confirmed", createdSeconds: 40})
	mustInsertBooking(t, fixture.db, bookingFixture{id: "booking-4", roomID: "room-2", accountID: "account-b", startSeconds: slotAt(10).Unix(), state: "confirmed", createdSeconds: 50})

	got, err := fixture.store.ConfirmedBookingsInRoom(context.Background(), "room-1", slotAt(9), slotAt(11))
	if err != nil {
		t.Fatalf("ConfirmedBookingsInRoom: %v", err)
	}
	if len(got) != 1 || got[0].ID != booking.BookingID("booking-1") {
		t.Fatalf("bookings = %+v, want only booking-1", got)
	}
}

func TestBookingsOfLeavesOutOtherAccountsAndOutOfRange(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a", "account-b")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 4)
	mustInsertBooking(t, fixture.db, bookingFixture{id: "booking-1", roomID: "room-1", accountID: "account-a", startSeconds: slotAt(10).Unix(), state: "confirmed", createdSeconds: 10})
	mustInsertBooking(t, fixture.db, bookingFixture{id: "booking-2", roomID: "room-1", accountID: "account-a", startSeconds: slotAt(10).AddDate(0, 0, 1).Unix(), state: "confirmed", createdSeconds: 20})
	mustInsertBooking(t, fixture.db, bookingFixture{id: "booking-3", roomID: "room-1", accountID: "account-b", startSeconds: slotAt(10).Unix(), state: "confirmed", createdSeconds: 30})

	got, err := fixture.store.BookingsOf(context.Background(), accounts.AccountID("account-a"), slotAt(9), slotAt(13))
	if err != nil {
		t.Fatalf("BookingsOf: %v", err)
	}
	if len(got) != 1 || got[0].Booking.ID != booking.BookingID("booking-1") {
		t.Fatalf("listings = %+v, want only account-a's booking-1", got)
	}
}
