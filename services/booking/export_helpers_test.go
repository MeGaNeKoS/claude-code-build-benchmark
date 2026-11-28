package booking

import (
	"fmt"
	"iter"
	"testing"
	"time"

	"roombooking/services/accounts"
)

type exportRun struct {
	rows              []ExportRow
	failure           error
	itemsAfterFailure int
}

func runExport(seq iter.Seq2[ExportRow, error]) exportRun {
	var run exportRun
	for row, err := range seq {
		switch {
		case run.failure != nil:
			run.itemsAfterFailure++
		case err != nil:
			run.failure = err
		default:
			run.rows = append(run.rows, row)
		}
	}
	return run
}

func exportBookingID(index int) BookingID {
	return BookingID(fmt.Sprintf("booking-%04d", index))
}

func exportBooking(index int, room RoomID, account accounts.AccountID, start time.Time) Booking {
	return Booking{
		ID:        exportBookingID(index),
		Account:   account,
		RoomID:    room,
		State:     StateConfirmed,
		Start:     start,
		CreatedAt: testStart.Add(time.Duration(index) * time.Second),
	}
}

func datePtr(t *testing.T, text string) *LocalDate {
	t.Helper()
	date := mustLocalDate(t, text)
	return &date
}

func exportQueryFor(t *testing.T, from, to string) ExportQuery {
	t.Helper()
	return ExportQuery{From: datePtr(t, from), To: datePtr(t, to)}
}
