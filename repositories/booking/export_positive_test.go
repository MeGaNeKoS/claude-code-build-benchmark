package booking

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"roombooking/services/booking"
)

func TestExportPageOrdersAndPagesEveryBooking(t *testing.T) {
	ts := openTestStore(t)
	seedExportOrdering(t, ts)
	page := exportWindow(9, 11)

	full := mustExportPage(t, ts.store, booking.ExportPage{From: page.From, To: page.To, Limit: 100})
	if got := listingIDs(full); !slices.Equal(got, exportOrderedIDs) {
		t.Fatalf("one read with Limit 100 = %v, want %v", got, exportOrderedIDs)
	}

	var joined []booking.BookingListing
	var after *booking.ExportCursor
	for {
		next := booking.ExportPage{From: page.From, To: page.To, Limit: 2, After: after}
		listings := mustExportPage(t, ts.store, next)
		if len(listings) > 2 {
			t.Fatalf("page returned %d rows, want at most 2", len(listings))
		}
		joined = append(joined, listings...)
		if len(listings) < 2 {
			break
		}
		after = cursorAfterListing(listings[len(listings)-1])
	}
	if got := listingIDs(joined); !slices.Equal(got, exportOrderedIDs) {
		t.Fatalf("pages joined to %v, want %v", got, exportOrderedIDs)
	}
}

func TestExportPageIncludesABookingStartingAtFromAndExcludesOneStartingAtTo(t *testing.T) {
	ts := openTestStore(t)
	seedAccounts(t, ts.db, "account-a")
	mustCreateRoom(t, ts.store, "room-1", "Meeting", 4)
	for _, fixture := range []exportBookingFixture{
		{id: "at-from", roomID: "room-1", accountID: "account-a", startHour: 9, state: booking.StateConfirmed, createdSeconds: 100},
		{id: "before-to", roomID: "room-1", accountID: "account-a", startHour: 10, state: booking.StateConfirmed, createdSeconds: 100},
		{id: "at-to", roomID: "room-1", accountID: "account-a", startHour: 11, state: booking.StateConfirmed, createdSeconds: 100},
	} {
		mustInsertBooking(t, ts.db, fixture.row())
	}

	listings := mustExportPage(t, ts.store, exportWindow(9, 11))

	if got := listingIDs(listings); !slices.Equal(got, []string{"at-from", "before-to"}) {
		t.Fatalf("range [9:00, 11:00) returned %v, want [at-from before-to]", got)
	}
}

func TestExportPageFiltersByRoomIncludingADeletedRoom(t *testing.T) {
	ts := openTestStore(t)
	seedExportOrdering(t, ts)
	deletedRoom := booking.RoomID("room-3")
	liveRoom := booking.RoomID("room-1")

	deleted := mustExportPage(t, ts.store, booking.ExportPage{From: slotAt(9), To: slotAt(11), Room: &deletedRoom, Limit: 100})
	live := mustExportPage(t, ts.store, booking.ExportPage{From: slotAt(9), To: slotAt(11), Room: &liveRoom, Limit: 100})

	if got := listingIDs(deleted); !slices.Equal(got, []string{"b-meet-a", "b-meet-d"}) {
		t.Fatalf("deleted room filter returned %v, want [b-meet-a b-meet-d]", got)
	}
	if got := listingIDs(live); !slices.Equal(got, []string{"b-meet-b", "b-meet-c", "b-meet-10"}) {
		t.Fatalf("live room filter returned %v, want [b-meet-b b-meet-c b-meet-10]", got)
	}
}

func TestExportPageReturnsBothStatesWithTheirStoredFields(t *testing.T) {
	ts := openTestStore(t)
	seedExportOrdering(t, ts)

	listings := mustExportPage(t, ts.store, exportWindow(9, 11))

	cancelled := listings[2]
	wantCancelled := booking.BookingListing{
		RoomName: "Meeting",
		Booking: booking.Booking{
			ID:          "b-meet-b",
			Account:     "account-b",
			RoomID:      "room-1",
			Start:       slotAt(9),
			State:       booking.StateCancelled,
			CreatedAt:   time.Unix(100, 0).UTC(),
			CancelledAt: slotAt(9).Add(30 * time.Minute),
		},
	}
	if !sameListing(cancelled, wantCancelled) {
		t.Fatalf("cancelled listing = %+v, want %+v", cancelled, wantCancelled)
	}
	confirmed := listings[0]
	if !confirmed.Booking.CancelledAt.IsZero() || confirmed.Booking.State != booking.StateConfirmed {
		t.Fatalf("confirmed listing = %+v, want state confirmed and zero CancelledAt", confirmed)
	}
}

func TestRoomInHistoryReturnsLiveAndDeletedRooms(t *testing.T) {
	ts := openTestStore(t)
	seedExportOrdering(t, ts)

	for _, id := range []booking.RoomID{"room-1", "room-3"} {
		room, err := ts.store.RoomInHistory(context.Background(), id)
		if err != nil {
			t.Fatalf("RoomInHistory(%s): %v", id, err)
		}
		if room.ID != id || room.Name != "Meeting" || room.Capacity != 4 {
			t.Fatalf("RoomInHistory(%s) = %+v, want room Meeting with capacity 4", id, room)
		}
	}
}

func TestExportBookingsYieldsAThousandBookingsInStoreOrder(t *testing.T) {
	const bookingCount = 1001
	ts := openTestStore(t)
	seedAccounts(t, ts.db, "account-a")
	mustCreateRoom(t, ts.store, "room-1", "Meeting", 4)
	base := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	for index := range bookingCount {
		mustInsertBooking(t, ts.db, bookingFixture{
			id:             fmt.Sprintf("export-%04d", index),
			roomID:         "room-1",
			accountID:      "account-a",
			startSeconds:   base.Add(time.Duration(index) * time.Hour).Unix(),
			state:          string(booking.StateConfirmed),
			createdSeconds: int64(100 + index),
		})
	}
	service := booking.NewService(booking.Deps{
		Store:    ts.store,
		Now:      func() time.Time { return base },
		NewID:    func() string { return "unused" },
		Location: time.UTC,
		Emails:   staticEmails{"account-a": "a@example.test"},
	})
	from, err := booking.ParseLocalDate("2026-12-07")
	if err != nil {
		t.Fatalf("ParseLocalDate: %v", err)
	}
	to, err := booking.ParseLocalDate("2027-01-17")
	if err != nil {
		t.Fatalf("ParseLocalDate: %v", err)
	}
	seq, err := service.ExportBookings(context.Background(), booking.ExportQuery{From: &from, To: &to})
	if err != nil {
		t.Fatalf("ExportBookings: %v", err)
	}
	var streamed []string
	for row, rowErr := range seq {
		if rowErr != nil {
			t.Fatalf("stream failed: %v", rowErr)
		}
		streamed = append(streamed, string(row.Booking.ID))
	}

	listings := mustExportPage(t, ts.store, booking.ExportPage{From: base, To: base.AddDate(0, 0, 42), Limit: 2000})
	if len(streamed) != bookingCount || !slices.Equal(streamed, listingIDs(listings)) {
		t.Fatalf("stream gave %d rows, want %d in the order of one ExportPage read of %d rows", len(streamed), bookingCount, len(listings))
	}
}
