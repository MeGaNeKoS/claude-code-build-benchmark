package booking

import (
	"strings"
	"testing"
)

func TestSchemaRefusesInvalidBookingRows(t *testing.T) {
	rows := []struct {
		label     string
		insert    bookingFixture
		wantError string
	}{
		{
			label:     "second confirmed booking for the same account and start",
			insert:    bookingFixture{id: "booking-2", roomID: "room-2", accountID: "account-a", startSeconds: 36000, state: "confirmed"},
			wantError: "UNIQUE constraint failed",
		},
		{
			label:     "state outside confirmed and cancelled",
			insert:    bookingFixture{id: "booking-2", roomID: "room-2", accountID: "account-b", startSeconds: 36000, state: "pending"},
			wantError: "CHECK constraint failed",
		},
		{
			label:     "room that does not exist",
			insert:    bookingFixture{id: "booking-2", roomID: "room-9", accountID: "account-b", startSeconds: 36000, state: "confirmed"},
			wantError: "FOREIGN KEY constraint failed",
		},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			fixture := openTestStore(t)
			seedSchemaRows(t, fixture.db)
			mustInsertBooking(t, fixture.db, bookingFixture{
				id: "booking-1", roomID: "room-1", accountID: "account-a", startSeconds: 36000, state: "confirmed",
			})
			err := insertBookingRow(fixture.db, row.insert)
			if err == nil {
				t.Fatal("insert succeeded, want the schema to refuse the row")
			}
			if !strings.Contains(err.Error(), row.wantError) {
				t.Fatalf("insert error = %v, want it to contain %q", err, row.wantError)
			}
		})
	}
}
