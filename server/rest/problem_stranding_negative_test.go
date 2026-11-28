package rest

import (
	"testing"

	"roombooking/services/booking"
)

func TestStrandedSlotsAppErrorReturnsOtherErrorsUnchanged(t *testing.T) {
	converted := strandedSlotsAppError(booking.ErrRoomNotFound, roomZone)

	if converted != booking.ErrRoomNotFound {
		t.Fatalf("converted error = %v, want the room not found error unchanged", converted)
	}
}
