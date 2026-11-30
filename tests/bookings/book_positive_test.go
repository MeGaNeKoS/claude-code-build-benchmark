package bookings_test

import (
	"net/http"
	"testing"
	"time"

	"roombooking/tests/harness"
)

const (
	fallBackSlotEarlier      = "2027-10-31T02:00:00+02:00"
	fallBackSlotLater        = "2027-10-31T02:00:00+01:00"
	fallBackEarlierSlotEnd   = "2027-10-31T02:00:00+01:00"
	fallBackLaterSlotEnd     = "2027-10-31T03:00:00+01:00"
	springForwardSlot        = "2027-03-28T02:00:00+01:00"
	springForwardSlotStart   = "2027-03-28T03:00:00+02:00"
	createdAtClock           = "2027-01-04T08:00:00+01:00"
	sameInstantAsTuesdaySlot = "2027-01-05T09:00:00Z"
	daysFromStartToOctober30 = 298
	extraHoursToOctober30    = 23
	daysFromStartToMarch27   = 82
)

func TestBookingIsConfirmedAndUTCFormBooksTheSameSlot(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 5, harness.AlwaysOpenHours())
	alice := signedInMember(t, instance, "alice@example.test")
	bob := signedInMember(t, instance, "bob@example.test")
	var booking bookingView
	instance.Book(t, alice, hall.ID, tuesdaySlotStart).RequireStatus(t, http.StatusCreated).Decode(t, &booking)
	requireConfirmedBooking(t, booking, hall.ID, tuesdaySlotStart)
	converted := bookSlot(t, instance, bob, hall.ID, sameInstantAsTuesdaySlot)
	if converted.SlotStart != tuesdaySlotStart {
		t.Errorf("Z form booked %s, want %s", converted.SlotStart, tuesdaySlotStart)
	}
	if seats := seatsTakenAt(t, instance, alice, hall.ID, tuesdayDate, tuesdaySlotStart); seats != 2 {
		t.Errorf("seats taken at 10:00 %d, want 2", seats)
	}
}

func requireConfirmedBooking(t *testing.T, booking bookingView, roomID int64, slotStart string) {
	t.Helper()
	if booking.ID <= 0 {
		t.Errorf("id %d, want a positive id", booking.ID)
	}
	if booking.RoomID != roomID || booking.RoomName != hallName {
		t.Errorf("room %d %q, want %d %q", booking.RoomID, booking.RoomName, roomID, hallName)
	}
	if booking.SlotStart != slotStart || booking.SlotEnd != tuesdaySlotEnd {
		t.Errorf("slot %s to %s, want %s to %s", booking.SlotStart, booking.SlotEnd, slotStart, tuesdaySlotEnd)
	}
	if booking.Status != "confirmed" {
		t.Errorf("status %q, want confirmed", booking.Status)
	}
	if booking.CreatedAt != createdAtClock {
		t.Errorf("created_at %s, want the clock %s", booking.CreatedAt, createdAtClock)
	}
	if booking.CancelledAt != nil {
		t.Errorf("cancelled_at %q, want null", *booking.CancelledAt)
	}
}

func TestSeatsAndOneHourPerPersonAreEnforced(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	roomA := createRoom(t, instance, "Room A", 2, harness.AlwaysOpenHours())
	roomB := createRoom(t, instance, "Room B", 5, harness.AlwaysOpenHours())
	first := signedInMember(t, instance, "first@example.test")
	second := signedInMember(t, instance, "second@example.test")
	third := signedInMember(t, instance, "third@example.test")
	firstBooking := bookSlot(t, instance, first, roomA.ID, tuesdaySlotStart)
	secondBooking := bookSlot(t, instance, second, roomA.ID, tuesdaySlotStart)
	instance.Book(t, third, roomA.ID, tuesdaySlotStart).RequireProblem(t, http.StatusConflict, slotFullCode)
	instance.Book(t, first, roomB.ID, tuesdaySlotStart).RequireProblem(t, http.StatusConflict, alreadyBookedCode)
	instance.CancelBooking(t, second, secondBooking.ID).RequireStatus(t, http.StatusOK)
	bookSlot(t, instance, third, roomA.ID, tuesdaySlotStart)
	instance.CancelBooking(t, first, firstBooking.ID).RequireStatus(t, http.StatusOK)
	bookSlot(t, instance, first, roomB.ID, tuesdaySlotStart)
}

func TestDaylightSavingChangesKeepBothWallClockHoursAsSlots(t *testing.T) {
	cases := []struct {
		name         string
		clockAdvance time.Duration
		run          func(t *testing.T, instance *harness.Instance)
	}{
		{
			name:         "fall back",
			clockAdvance: daysFromStartToOctober30*24*time.Hour + extraHoursToOctober30*time.Hour,
			run:          requireFallBackSlotsAreDistinct,
		},
		{
			name:         "spring forward",
			clockAdvance: daysFromStartToMarch27 * 24 * time.Hour,
			run:          requireSpringForwardSlotIsBooked,
		},
	}
	for _, daylightCase := range cases {
		t.Run(daylightCase.name, func(t *testing.T) {
			instance := harness.Start(t, harness.Options{})
			instance.Clock.Advance(daylightCase.clockAdvance)
			daylightCase.run(t, instance)
		})
	}
}

func requireFallBackSlotsAreDistinct(t *testing.T, instance *harness.Instance) {
	t.Helper()
	hall := createRoom(t, instance, hallName, 5, harness.AlwaysOpenHours())
	alice := signedInMember(t, instance, "alice@example.test")
	bob := signedInMember(t, instance, "bob@example.test")
	earlier := bookSlot(t, instance, alice, hall.ID, fallBackSlotEarlier)
	if earlier.SlotEnd != fallBackEarlierSlotEnd {
		t.Errorf("earlier slot ends %s, want %s", earlier.SlotEnd, fallBackEarlierSlotEnd)
	}
	later := bookSlot(t, instance, bob, hall.ID, fallBackSlotLater)
	if later.SlotEnd != fallBackLaterSlotEnd {
		t.Errorf("later slot ends %s, want %s", later.SlotEnd, fallBackLaterSlotEnd)
	}
	bookSlot(t, instance, alice, hall.ID, fallBackSlotLater)
	if held := len(myBookings(t, instance, alice)); held != 2 {
		t.Errorf("alice holds %d bookings, want 2", held)
	}
}

func requireSpringForwardSlotIsBooked(t *testing.T, instance *harness.Instance) {
	t.Helper()
	hall := createRoom(t, instance, hallName, 5, harness.AlwaysOpenHours())
	alice := signedInMember(t, instance, "alice@example.test")
	booking := bookSlot(t, instance, alice, hall.ID, springForwardSlot)
	if booking.SlotStart != springForwardSlotStart {
		t.Errorf("slot starts %s, want %s", booking.SlotStart, springForwardSlotStart)
	}
}
