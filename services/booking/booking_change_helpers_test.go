package booking

import (
	"testing"

	"roombooking/services/accounts"
)

func changeFixture(t *testing.T, id BookingID, account accounts.AccountID, roomID RoomID, start string) Booking {
	t.Helper()
	return Booking{
		ID:        id,
		Account:   account,
		RoomID:    roomID,
		Start:     mustParseInstant(t, start),
		State:     StateConfirmed,
		CreatedAt: mustParseInstant(t, "2026-05-01T09:00:00Z"),
	}
}
