package booking

import (
	"database/sql"
	"testing"
)

func TestSchemaAcceptsConfirmedBookingAfterCancelledOneSameHour(t *testing.T) {
	fixture := openTestStore(t)
	seedSchemaRows(t, fixture.db)
	mustInsertBooking(t, fixture.db, bookingFixture{
		id: "booking-1", roomID: "room-1", accountID: "account-a", startSeconds: 36000,
		state: "cancelled", cancelledSeconds: sql.NullInt64{Int64: 36100, Valid: true},
	})
	mustInsertBooking(t, fixture.db, bookingFixture{
		id: "booking-2", roomID: "room-2", accountID: "account-a", startSeconds: 36000, state: "confirmed",
	})
}
