package bookings

import (
	"net/http"
	"testing"

	"roombooking/tests/testapp"
)

func TestOwnerCancelFreesTheSeatForRebooking(t *testing.T) {
	t.Parallel()
	program, baseURL, admin := startedProgram(t, testapp.Options{})
	member := testapp.MemberToken(t, baseURL, "member@example.com")
	roomID := createRoom(t, baseURL, admin, "Single seat", 1, hoursEveryDay(openHour, closeHour))
	booked := decodeBooking(t, bookRoom(t, baseURL, member, roomID, slotStart))
	if booked.CancelledAt != nil {
		t.Errorf("confirmed booking cancelled_at = %q, want null", *booked.CancelledAt)
	}

	got := cancelBooking(t, baseURL, member, booked.ID)

	if got.status != http.StatusOK {
		t.Fatalf("cancel: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}
	cancelled := decodeBooking(t, got)
	if cancelled.Status != bookingStatusCancelled {
		t.Errorf("status = %q, want %q", cancelled.Status, bookingStatusCancelled)
	}
	if cancelled.CancelledAt == nil || *cancelled.CancelledAt != "2026-01-01T09:00:00Z" {
		t.Errorf("cancelled_at = %v, want the clock's 2026-01-01T09:00:00Z", cancelled.CancelledAt)
	}
	if seats := seatsTakenAt(t, baseURL, member, roomID, "2026-01-02", slotStart); seats != 0 {
		t.Errorf("seats taken after cancel = %d, want 0", seats)
	}
	if listed := listOwnBookings(t, baseURL, member); len(listed.Bookings) != 0 {
		t.Errorf("own bookings after cancel = %d, want 0", len(listed.Bookings))
	}

	rebooked := bookRoom(t, baseURL, member, roomID, slotStart)

	if rebooked.status != http.StatusCreated {
		t.Fatalf("rebook: status = %d, want %d; body %s", rebooked.status, http.StatusCreated, rebooked.body)
	}
	if rows := countRows(t, program.DatabasePath, "SELECT COUNT(*) FROM bookings WHERE room_id = ? AND status = ?", roomID, bookingStatusKept); rows != 1 {
		t.Errorf("confirmed bookings = %d, want 1", rows)
	}
}
