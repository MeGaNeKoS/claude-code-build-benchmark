package booking

import (
	"context"
	"testing"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

func TestConfirmedBookingsInRoomReturnsStartThenCreationOrder(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a", "account-b", "account-c")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 4)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 4)
	mustInsertBooking(t, fixture.db, bookingFixture{id: "booking-1", roomID: "room-1", accountID: "account-a", startSeconds: slotAt(9).Unix(), state: "confirmed", createdSeconds: 50})
	mustInsertBooking(t, fixture.db, bookingFixture{id: "booking-2", roomID: "room-1", accountID: "account-a", startSeconds: slotAt(10).Unix(), state: "confirmed", createdSeconds: 200})
	mustInsertBooking(t, fixture.db, bookingFixture{id: "booking-3", roomID: "room-1", accountID: "account-b", startSeconds: slotAt(10).Unix(), state: "confirmed", createdSeconds: 100})
	mustInsertBooking(t, fixture.db, bookingFixture{id: "booking-4", roomID: "room-1", accountID: "account-c", startSeconds: slotAt(11).Unix(), state: "cancelled", createdSeconds: 60, cancelledSeconds: nullSeconds(120)})
	mustInsertBooking(t, fixture.db, bookingFixture{id: "booking-5", roomID: "room-2", accountID: "account-c", startSeconds: slotAt(10).Unix(), state: "confirmed", createdSeconds: 70})

	got, err := fixture.store.ConfirmedBookingsInRoom(context.Background(), "room-1", slotAt(9), slotAt(11))
	if err != nil {
		t.Fatalf("ConfirmedBookingsInRoom: %v", err)
	}
	wantIDs := []booking.BookingID{"booking-1", "booking-3", "booking-2"}
	if len(got) != len(wantIDs) {
		t.Fatalf("bookings = %d, want %d", len(got), len(wantIDs))
	}
	for i, want := range wantIDs {
		if got[i].ID != want {
			t.Fatalf("bookings[%d] = %s, want %s", i, got[i].ID, want)
		}
	}
}

func TestBookingsOfListsOwnBookingsWithRoomNames(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a", "account-b")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 4)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 4)
	mustCreateRoom(t, fixture.store, "room-3", "Old", 4)
	mustInsertBooking(t, fixture.db, bookingFixture{id: "booking-1", roomID: "room-1", accountID: "account-a", startSeconds: slotAt(10).Unix(), state: "confirmed", createdSeconds: 10})
	mustInsertBooking(t, fixture.db, bookingFixture{id: "booking-2", roomID: "room-2", accountID: "account-a", startSeconds: slotAt(11).Unix(), state: "cancelled", createdSeconds: 20, cancelledSeconds: nullSeconds(30)})
	mustInsertBooking(t, fixture.db, bookingFixture{id: "booking-3", roomID: "room-3", accountID: "account-a", startSeconds: slotAt(12).Unix(), state: "confirmed", createdSeconds: 40})
	mustSoftDeleteRoom(t, fixture.db, "room-3")
	mustInsertBooking(t, fixture.db, bookingFixture{id: "booking-4", roomID: "room-1", accountID: "account-b", startSeconds: slotAt(10).Unix(), state: "confirmed", createdSeconds: 50})

	got, err := fixture.store.BookingsOf(context.Background(), accounts.AccountID("account-a"), slotAt(9), slotAt(13))
	if err != nil {
		t.Fatalf("BookingsOf: %v", err)
	}
	wantIDs := []booking.BookingID{"booking-1", "booking-2", "booking-3"}
	wantRooms := []string{"Meeting", "Lab", "Old"}
	if len(got) != len(wantIDs) {
		t.Fatalf("listings = %d, want %d", len(got), len(wantIDs))
	}
	for i := range wantIDs {
		if got[i].Booking.ID != wantIDs[i] || got[i].RoomName != wantRooms[i] {
			t.Fatalf("listing[%d] = %s in %q, want %s in %q", i, got[i].Booking.ID, got[i].RoomName, wantIDs[i], wantRooms[i])
		}
	}
}

func TestBookingsOfRoundTripsEveryField(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 4)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 4)
	mustInsertBooking(t, fixture.db, bookingFixture{id: "booking-1", roomID: "room-1", accountID: "account-a", startSeconds: slotAt(10).Unix(), state: "confirmed", createdSeconds: bookingTestNow().Unix()})
	mustInsertBooking(t, fixture.db, bookingFixture{id: "booking-2", roomID: "room-2", accountID: "account-a", startSeconds: slotAt(11).Unix(), state: "cancelled", createdSeconds: bookingTestNow().Unix(), cancelledSeconds: nullSeconds(bookingTestNow().Add(time.Hour).Unix())})

	got, err := fixture.store.BookingsOf(context.Background(), accounts.AccountID("account-a"), slotAt(9), slotAt(13))
	if err != nil {
		t.Fatalf("BookingsOf: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("listings = %d, want 2", len(got))
	}
	confirmed := got[0].Booking
	if confirmed.ID != "booking-1" || confirmed.RoomID != "room-1" || confirmed.Account != "account-a" ||
		!confirmed.Start.Equal(slotAt(10)) || confirmed.State != booking.StateConfirmed ||
		!confirmed.CreatedAt.Equal(bookingTestNow()) || !confirmed.CancelledAt.IsZero() {
		t.Fatalf("confirmed booking = %+v, want every field round tripped with no cancelled at", confirmed)
	}
	cancelled := got[1].Booking
	if cancelled.State != booking.StateCancelled || !cancelled.CancelledAt.Equal(bookingTestNow().Add(time.Hour)) {
		t.Fatalf("cancelled booking = %+v, want state cancelled and cancelled at set", cancelled)
	}
}
