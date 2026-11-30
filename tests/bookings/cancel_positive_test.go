package bookings_test

import (
	"net/http"
	"testing"
	"time"

	"roombooking/tests/harness"
)

const (
	cancelDelay                 = 5 * time.Minute
	cancelledAtAfterCancelDelay = "2027-01-04T08:05:00+01:00"
	cancelledStatus             = "cancelled"
)

func TestOwnerCancelKeepsTheRowAndStampsIt(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 5, harness.AlwaysOpenHours())
	alice := signedInMember(t, instance, aliceEmail)
	booked := bookSlot(t, instance, alice, hall.ID, tuesdaySlotStart)
	instance.Clock.Advance(cancelDelay)
	var cancelled bookingView
	instance.CancelBooking(t, alice, booked.ID).RequireStatus(t, http.StatusOK).Decode(t, &cancelled)
	if cancelled.Status != cancelledStatus {
		t.Errorf("response status %q, want %q", cancelled.Status, cancelledStatus)
	}
	if cancelled.CancelledAt == nil || *cancelled.CancelledAt != cancelledAtAfterCancelDelay {
		t.Errorf("response cancelled_at %v, want %s", cancelled.CancelledAt, cancelledAtAfterCancelDelay)
	}
	if cancelled.CreatedAt != booked.CreatedAt {
		t.Errorf("created_at %q changed to %q", booked.CreatedAt, cancelled.CreatedAt)
	}
	row := instance.BookingRowOf(t, booked.ID)
	if row.Status != cancelledStatus {
		t.Errorf("row status %q, want %q", row.Status, cancelledStatus)
	}
	if row.CancelledAt == nil || *row.CancelledAt != instance.Clock.Now().Unix() {
		t.Errorf("row cancelled_at %v, want %d", row.CancelledAt, instance.Clock.Now().Unix())
	}
}

func TestCancelFreesTheSeatAndTheHour(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	seatRoom := createRoom(t, instance, "Seat", 1, harness.AlwaysOpenHours())
	otherRoom := createRoom(t, instance, "Other", 1, harness.AlwaysOpenHours())
	alice := signedInMember(t, instance, aliceEmail)
	bob := signedInMember(t, instance, bobEmail)
	booked := bookSlot(t, instance, alice, seatRoom.ID, tuesdaySlotStart)
	instance.Book(t, bob, seatRoom.ID, tuesdaySlotStart).RequireProblem(t, http.StatusConflict, slotFullCode)
	instance.CancelBooking(t, alice, booked.ID).RequireStatus(t, http.StatusOK)
	if taken := seatsTakenAt(t, instance, alice, seatRoom.ID, tuesdayDate, tuesdaySlotStart); taken != 0 {
		t.Errorf("seats taken %d after cancel, want 0", taken)
	}
	bookSlot(t, instance, bob, seatRoom.ID, tuesdaySlotStart)
	bookSlot(t, instance, alice, otherRoom.ID, tuesdaySlotStart)
}

func TestCancelledBookingLeavesMyBookings(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 5, harness.AlwaysOpenHours())
	alice := signedInMember(t, instance, aliceEmail)
	booked := bookSlot(t, instance, alice, hall.ID, tuesdaySlotStart)
	instance.CancelBooking(t, alice, booked.ID).RequireStatus(t, http.StatusOK)
	if listed := myBookings(t, instance, alice); len(listed) != 0 {
		t.Errorf("alice lists %d bookings after cancel, want 0", len(listed))
	}
}
