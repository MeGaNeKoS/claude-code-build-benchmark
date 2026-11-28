package booking

import (
	"context"
	"testing"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

type staticEmails map[accounts.AccountID]accounts.Email

func (emails staticEmails) EmailsByID(_ context.Context, ids []accounts.AccountID) (map[accounts.AccountID]accounts.Email, error) {
	found := make(map[accounts.AccountID]accounts.Email, len(ids))
	for _, id := range ids {
		found[id] = emails[id]
	}
	return found, nil
}

type exportBookingFixture struct {
	id, roomID, accountID string
	startHour             int
	state                 booking.State
	createdSeconds        int64
	cancelledSeconds      int64
}

func (fixture exportBookingFixture) row() bookingFixture {
	row := bookingFixture{
		id:             fixture.id,
		roomID:         fixture.roomID,
		accountID:      fixture.accountID,
		startSeconds:   slotAt(fixture.startHour).Unix(),
		state:          string(fixture.state),
		createdSeconds: fixture.createdSeconds,
	}
	if fixture.cancelledSeconds != 0 {
		row.cancelledSeconds = nullSeconds(fixture.cancelledSeconds)
	}
	return row
}

func seedExportOrdering(t *testing.T, ts testStore) {
	t.Helper()
	seedAccounts(t, ts.db, "account-a", "account-b")
	mustCreateRoom(t, ts.store, "room-3", "Meeting", 4)
	mustSoftDeleteRoom(t, ts.db, "room-3")
	mustCreateRoom(t, ts.store, "room-1", "Meeting", 4)
	mustCreateRoom(t, ts.store, "room-2", "Lab", 4)
	cancelled := booking.StateCancelled
	confirmed := booking.StateConfirmed
	for _, fixture := range []exportBookingFixture{
		{id: "b-lab-9", roomID: "room-2", accountID: "account-a", startHour: 9, state: confirmed, createdSeconds: 100},
		{id: "b-meet-a", roomID: "room-3", accountID: "account-b", startHour: 9, state: confirmed, createdSeconds: 100},
		{id: "b-meet-b", roomID: "room-1", accountID: "account-b", startHour: 9, state: cancelled, createdSeconds: 100, cancelledSeconds: slotAt(9).Add(30 * time.Minute).Unix()},
		{id: "b-meet-c", roomID: "room-1", accountID: "account-a", startHour: 9, state: cancelled, createdSeconds: 200, cancelledSeconds: slotAt(9).Add(45 * time.Minute).Unix()},
		{id: "b-lab-10", roomID: "room-2", accountID: "account-b", startHour: 10, state: confirmed, createdSeconds: 100},
		{id: "b-meet-10", roomID: "room-1", accountID: "account-a", startHour: 10, state: confirmed, createdSeconds: 100},
		{id: "b-meet-d", roomID: "room-3", accountID: "account-b", startHour: 10, state: cancelled, createdSeconds: 100, cancelledSeconds: slotAt(10).Add(5 * time.Minute).Unix()},
	} {
		mustInsertBooking(t, ts.db, fixture.row())
	}
	mustInsertWaitingEntry(t, ts.db, waitingEntryFixture{
		id: "entry-1", roomID: "room-1", accountID: "account-b", state: "waiting",
		startSeconds: slotAt(9).Unix(), joinedSeconds: 100,
	})
}

var exportOrderedIDs = []string{"b-lab-9", "b-meet-a", "b-meet-b", "b-meet-c", "b-lab-10", "b-meet-10", "b-meet-d"}

func exportWindow(from, to int) booking.ExportPage {
	return booking.ExportPage{From: slotAt(from), To: slotAt(to), Limit: 100}
}

func listingIDs(listings []booking.BookingListing) []string {
	ids := make([]string, 0, len(listings))
	for _, listing := range listings {
		ids = append(ids, string(listing.Booking.ID))
	}
	return ids
}

func cursorAfterListing(listing booking.BookingListing) *booking.ExportCursor {
	return &booking.ExportCursor{
		Start:     listing.Booking.Start,
		RoomName:  listing.RoomName,
		CreatedAt: listing.Booking.CreatedAt,
		ID:        listing.Booking.ID,
	}
}

func mustExportPage(t *testing.T, store *Store, page booking.ExportPage) []booking.BookingListing {
	t.Helper()
	listings, err := store.ExportPage(context.Background(), page)
	if err != nil {
		t.Fatalf("ExportPage: %v", err)
	}
	return listings
}

func sameListing(got, want booking.BookingListing) bool {
	return got.RoomName == want.RoomName &&
		got.Booking.ID == want.Booking.ID &&
		got.Booking.Account == want.Booking.Account &&
		got.Booking.RoomID == want.Booking.RoomID &&
		got.Booking.State == want.Booking.State &&
		got.Booking.Start.Equal(want.Booking.Start) &&
		got.Booking.CreatedAt.Equal(want.Booking.CreatedAt) &&
		got.Booking.CancelledAt.Equal(want.Booking.CancelledAt)
}
