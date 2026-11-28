package booking

import (
	"context"
	"testing"
	"time"

	"roombooking/services/accounts"
)

func TestExportRangeAcceptsDatesWithinTheLimit(t *testing.T) {
	rows := []struct {
		name     string
		from, to string
	}{
		{name: "one day", from: "2026-01-01", to: "2026-01-01"},
		{name: "366 days apart", from: "2026-01-01", to: "2027-01-02"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			first, last, err := exportRange(datePtr(t, row.from), datePtr(t, row.to))
			if err != nil {
				t.Fatalf("exportRange(%s, %s): %v", row.from, row.to, err)
			}
			if first.String() != row.from || last.String() != row.to {
				t.Fatalf("exportRange returned %s and %s, want %s and %s", first, last, row.from, row.to)
			}
		})
	}
}

func TestExportBookingsStreamsEveryBookingAcrossPages(t *testing.T) {
	const bookingCount = 1001
	bookings := make([]Booking, 0, bookingCount)
	for index := range bookingCount {
		bookings = append(bookings, exportBooking(index, "room-1", "account-1", testStart))
	}
	store := &fakeStore{rooms: []Room{{ID: "room-1", Name: "Blue"}}, bookings: bookings}
	emails := &fakeEmails{emails: map[accounts.AccountID]accounts.Email{"account-1": "one@example.test"}}
	seq, err := rigWithEmails(store, emails, testStart).ExportBookings(context.Background(), exportQueryFor(t, "2026-11-29", "2026-11-29"))
	if err != nil {
		t.Fatalf("ExportBookings: %v", err)
	}

	run := runExport(seq)

	if run.failure != nil {
		t.Fatalf("stream failed: %v", run.failure)
	}
	if len(run.rows) != bookingCount {
		t.Fatalf("got %d rows, want %d", len(run.rows), bookingCount)
	}
	for index, row := range run.rows {
		if row.Booking.ID != exportBookingID(index) || row.RoomName != "Blue" || row.Email != "one@example.test" {
			t.Fatalf("row %d = %+v, want booking %s in room Blue", index, row, exportBookingID(index))
		}
	}
	if len(store.exportPages) != 3 {
		t.Fatalf("store read %d times, want 3", len(store.exportPages))
	}
	if store.exportPages[1].After.ID != exportBookingID(499) {
		t.Fatalf("second read after %s, want %s", store.exportPages[1].After.ID, exportBookingID(499))
	}
	if store.exportPages[2].After.ID != exportBookingID(999) {
		t.Fatalf("third read after %s, want %s", store.exportPages[2].After.ID, exportBookingID(999))
	}
}

func TestExportBookingsAcceptsADeletedRoom(t *testing.T) {
	store := &fakeStore{
		deletedRooms: []Room{{ID: "room-old", Name: "Retired"}},
		bookings:     []Booking{exportBooking(0, "room-old", "account-1", testStart)},
	}
	emails := &fakeEmails{emails: map[accounts.AccountID]accounts.Email{"account-1": "one@example.test"}}
	query := exportQueryFor(t, "2026-11-29", "2026-11-29")
	roomID := RoomID("room-old")
	query.Room = &roomID

	seq, err := rigWithEmails(store, emails, testStart).ExportBookings(context.Background(), query)
	if err != nil {
		t.Fatalf("ExportBookings for a deleted room: %v", err)
	}

	run := runExport(seq)
	if run.failure != nil || len(run.rows) != 1 || run.rows[0].RoomName != "Retired" {
		t.Fatalf("got rows %+v and failure %v, want one row in room Retired", run.rows, run.failure)
	}
}

func TestExportBookingsReadsTheLocalDayInTheSystemZone(t *testing.T) {
	berlin := mustLocation(t, "Europe/Berlin")
	store := &fakeStore{rooms: []Room{{ID: "room-1", Name: "Blue"}}}
	service := NewService(Deps{
		Store:    store,
		Now:      func() time.Time { return testStart },
		NewID:    func() string { return "booking-1" },
		Location: berlin,
		Emails:   &fakeEmails{},
	})
	roomID := RoomID("room-1")
	query := exportQueryFor(t, "2026-03-29", "2026-03-29")
	query.Room = &roomID

	seq, err := service.ExportBookings(context.Background(), query)
	if err != nil {
		t.Fatalf("ExportBookings: %v", err)
	}
	runExport(seq)

	if len(store.exportPages) != 1 {
		t.Fatalf("store read %d times, want 1", len(store.exportPages))
	}
	page := store.exportPages[0]
	if !page.From.Equal(mustParseInstant(t, "2026-03-28T23:00:00Z")) {
		t.Fatalf("page From = %s, want 2026-03-28T23:00:00Z", page.From)
	}
	if !page.To.Equal(mustParseInstant(t, "2026-03-29T22:00:00Z")) {
		t.Fatalf("page To = %s, want 2026-03-29T22:00:00Z", page.To)
	}
	if page.Room == nil || *page.Room != roomID {
		t.Fatalf("page Room = %v, want %s", page.Room, roomID)
	}
	if page.Limit != exportPageSize {
		t.Fatalf("page Limit = %d, want %d", page.Limit, exportPageSize)
	}
}

func TestExportBookingsAsksForEachPagesAccountsOnce(t *testing.T) {
	bookings := make([]Booking, 0, exportPageSize)
	for index := range exportPageSize {
		account := accounts.AccountID("account-1")
		if index%2 == 1 {
			account = "account-2"
		}
		bookings = append(bookings, exportBooking(index, "room-1", account, testStart))
	}
	store := &fakeStore{rooms: []Room{{ID: "room-1", Name: "Blue"}}, bookings: bookings}
	emails := &fakeEmails{emails: map[accounts.AccountID]accounts.Email{
		"account-1": "one@example.test",
		"account-2": "two@example.test",
	}}
	seq, err := rigWithEmails(store, emails, testStart).ExportBookings(context.Background(), exportQueryFor(t, "2026-11-29", "2026-11-29"))
	if err != nil {
		t.Fatalf("ExportBookings: %v", err)
	}

	run := runExport(seq)

	if run.failure != nil || len(run.rows) != exportPageSize {
		t.Fatalf("got %d rows and failure %v, want %d rows", len(run.rows), run.failure, exportPageSize)
	}
	if len(emails.calls) != 2 {
		t.Fatalf("email lookups = %d, want one per page (2)", len(emails.calls))
	}
	if len(emails.calls[0]) != 2 {
		t.Fatalf("first page asked for %d IDs, want 2", len(emails.calls[0]))
	}
}

func TestExportBookingsStopsReadingWhenTheConsumerBreaks(t *testing.T) {
	bookings := make([]Booking, 0, 1001)
	for index := range 1001 {
		bookings = append(bookings, exportBooking(index, "room-1", "account-1", testStart))
	}
	store := &fakeStore{rooms: []Room{{ID: "room-1", Name: "Blue"}}, bookings: bookings}
	emails := &fakeEmails{emails: map[accounts.AccountID]accounts.Email{"account-1": "one@example.test"}}
	seq, err := rigWithEmails(store, emails, testStart).ExportBookings(context.Background(), exportQueryFor(t, "2026-11-29", "2026-11-29"))
	if err != nil {
		t.Fatalf("ExportBookings: %v", err)
	}

	for _, rowErr := range seq {
		if rowErr != nil {
			t.Fatalf("first item failed: %v", rowErr)
		}
		break
	}

	if len(store.exportPages) != 1 {
		t.Fatalf("store read %d times after a break, want 1", len(store.exportPages))
	}
}
