package booking

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"roombooking/services/accounts"
)

func TestExportRangeRefusesMissingAndMisorderedDates(t *testing.T) {
	rows := []struct {
		name     string
		from, to *LocalDate
		problems []FieldProblem
	}{
		{
			name:     "missing from",
			to:       datePtr(t, "2026-01-01"),
			problems: []FieldProblem{{Field: fieldFrom, Code: codeRequired}},
		},
		{
			name:     "missing to",
			from:     datePtr(t, "2026-01-01"),
			problems: []FieldProblem{{Field: fieldTo, Code: codeRequired}},
		},
		{
			name: "both missing",
			problems: []FieldProblem{
				{Field: fieldFrom, Code: codeRequired},
				{Field: fieldTo, Code: codeRequired},
			},
		},
		{
			name:     "to before from",
			from:     datePtr(t, "2026-01-01"),
			to:       datePtr(t, "2025-12-31"),
			problems: []FieldProblem{{Field: fieldTo, Code: codeBeforeFrom}},
		},
		{
			name:     "more than 366 days apart",
			from:     datePtr(t, "2026-01-01"),
			to:       datePtr(t, "2027-01-03"),
			problems: []FieldProblem{{Field: fieldTo, Code: codeRangeTooLong}},
		},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			_, _, err := exportRange(row.from, row.to)
			var validation *ValidationError
			if !errors.As(err, &validation) {
				t.Fatalf("exportRange error = %v, want *ValidationError", err)
			}
			if !slices.Equal(validation.Fields, row.problems) {
				t.Fatalf("problems = %+v, want %+v", validation.Fields, row.problems)
			}
		})
	}
}

func TestExportBookingsRefusesAnUnknownRoomBeforeReadingPages(t *testing.T) {
	store := &fakeStore{}
	roomID := RoomID("room-missing")
	query := exportQueryFor(t, "2026-11-29", "2026-11-29")
	query.Room = &roomID

	seq, err := bookingRig(store, testStart).ExportBookings(context.Background(), query)

	if !errors.Is(err, ErrRoomNotFound) {
		t.Fatalf("ExportBookings error = %v, want ErrRoomNotFound", err)
	}
	if seq != nil {
		t.Fatal("ExportBookings returned a sequence alongside an error")
	}
	if len(store.exportPages) != 0 {
		t.Fatalf("store read %d pages before refusing, want 0", len(store.exportPages))
	}
}

func TestExportBookingsYieldsAPageReadFailureAfterTheRowsBeforeIt(t *testing.T) {
	bookings := make([]Booking, 0, 1001)
	for index := range 1001 {
		bookings = append(bookings, exportBooking(index, "room-1", "account-1", testStart))
	}
	pageErr := errors.New("store unavailable")
	store := &fakeStore{
		rooms:         []Room{{ID: "room-1", Name: "Blue"}},
		bookings:      bookings,
		exportPageErr: pageErr,
		exportErrCall: 2,
	}
	emails := &fakeEmails{emails: map[accounts.AccountID]accounts.Email{"account-1": "one@example.test"}}
	seq, err := rigWithEmails(store, emails, testStart).ExportBookings(context.Background(), exportQueryFor(t, "2026-11-29", "2026-11-29"))
	if err != nil {
		t.Fatalf("ExportBookings: %v", err)
	}

	run := runExport(seq)

	if len(run.rows) != exportPageSize {
		t.Fatalf("got %d rows before the failure, want %d", len(run.rows), exportPageSize)
	}
	if !errors.Is(run.failure, pageErr) {
		t.Fatalf("failure = %v, want %v", run.failure, pageErr)
	}
	if run.itemsAfterFailure != 0 {
		t.Fatalf("%d items came after the failure, want 0", run.itemsAfterFailure)
	}
}

func TestExportBookingsYieldsAnEmailLookupFailureOnTheFirstPage(t *testing.T) {
	lookupErr := errors.New("accounts unavailable")
	store := &fakeStore{
		rooms:    []Room{{ID: "room-1", Name: "Blue"}},
		bookings: []Booking{exportBooking(0, "room-1", "account-1", testStart)},
	}
	emails := &fakeEmails{err: lookupErr}
	seq, err := rigWithEmails(store, emails, testStart).ExportBookings(context.Background(), exportQueryFor(t, "2026-11-29", "2026-11-29"))
	if err != nil {
		t.Fatalf("ExportBookings: %v", err)
	}

	run := runExport(seq)

	if len(run.rows) != 0 {
		t.Fatalf("got %d rows, want none before the lookup error", len(run.rows))
	}
	if !errors.Is(run.failure, lookupErr) {
		t.Fatalf("failure = %v, want %v", run.failure, lookupErr)
	}
	if run.itemsAfterFailure != 0 {
		t.Fatalf("%d items came after the failure, want 0", run.itemsAfterFailure)
	}
}

func TestExportBookingsNamesTheBookingWhoseAccountHasNoEmail(t *testing.T) {
	store := &fakeStore{
		rooms:    []Room{{ID: "room-1", Name: "Blue"}},
		bookings: []Booking{exportBooking(0, "room-1", "account-1", testStart)},
	}
	emails := &fakeEmails{emails: map[accounts.AccountID]accounts.Email{}}
	seq, err := rigWithEmails(store, emails, testStart).ExportBookings(context.Background(), exportQueryFor(t, "2026-11-29", "2026-11-29"))
	if err != nil {
		t.Fatalf("ExportBookings: %v", err)
	}

	run := runExport(seq)

	if run.failure == nil || !strings.Contains(run.failure.Error(), string(exportBookingID(0))) {
		t.Fatalf("failure = %v, want an error naming %s", run.failure, exportBookingID(0))
	}
	if len(run.rows) != 0 {
		t.Fatalf("got %d rows, want none", len(run.rows))
	}
}
