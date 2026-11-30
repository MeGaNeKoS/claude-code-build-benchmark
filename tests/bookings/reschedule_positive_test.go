package bookings_test

import (
	"net/http"
	"reflect"
	"testing"

	"roombooking/tests/harness"
)

const (
	rescheduleTargetStart = "2027-01-05T14:00:00+01:00"
	rescheduleTargetEnd   = "2027-01-05T15:00:00+01:00"
	rescheduleNoonStart   = "2027-01-05T12:00:00+01:00"
	rescheduleNoonEnd     = "2027-01-05T13:00:00+01:00"
	shopName              = "Shop"
)

type rescheduleFixture struct {
	instance *harness.Instance
	hall     roomView
	shop     roomView
	alice    string
	booked   bookingView
}

func newRescheduleFixture(t *testing.T) rescheduleFixture {
	t.Helper()
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 5, harness.AlwaysOpenHours())
	shop := createRoom(t, instance, shopName, 5, harness.AlwaysOpenHours())
	alice := signedInMember(t, instance, aliceEmail)
	booked := bookSlot(t, instance, alice, hall.ID, tuesdaySlotStart)
	return rescheduleFixture{instance: instance, hall: hall, shop: shop, alice: alice, booked: booked}
}

func TestRescheduleMovesTheBookingAndFreesTheOldSeat(t *testing.T) {
	fixture := newRescheduleFixture(t)
	instance := fixture.instance
	var moved bookingView
	instance.Reschedule(t, fixture.alice, fixture.booked.ID, fixture.shop.ID, rescheduleTargetStart).RequireStatus(t, http.StatusOK).Decode(t, &moved)
	want := bookingView{
		ID:        fixture.booked.ID,
		RoomID:    fixture.shop.ID,
		RoomName:  shopName,
		SlotStart: rescheduleTargetStart,
		SlotEnd:   rescheduleTargetEnd,
		Status:    "confirmed",
		CreatedAt: fixture.booked.CreatedAt,
	}
	if !reflect.DeepEqual(moved, want) {
		t.Errorf("moved booking %+v, want %+v", moved, want)
	}
	if taken := seatsTakenAt(t, instance, fixture.alice, fixture.hall.ID, tuesdayDate, tuesdaySlotStart); taken != 0 {
		t.Errorf("hall seats taken %d at 10:00 after move, want 0", taken)
	}
	if taken := seatsTakenAt(t, instance, fixture.alice, fixture.shop.ID, tuesdayDate, rescheduleTargetStart); taken != 1 {
		t.Errorf("shop seats taken %d at 14:00 after move, want 1", taken)
	}
	if listed := myBookings(t, instance, fixture.alice); !reflect.DeepEqual(listed, []bookingView{want}) {
		t.Errorf("alice lists %+v, want only %+v", listed, want)
	}
}

func TestRescheduleToAnotherRoomOrAnotherHourIsAccepted(t *testing.T) {
	rows := []struct {
		name      string
		room      func(fixture rescheduleFixture) roomView
		slotStart string
		slotEnd   string
	}{
		{name: "same hour in another room", room: func(fixture rescheduleFixture) roomView { return fixture.shop }, slotStart: tuesdaySlotStart, slotEnd: tuesdaySlotEnd},
		{name: "same room at another hour", room: func(fixture rescheduleFixture) roomView { return fixture.hall }, slotStart: rescheduleNoonStart, slotEnd: rescheduleNoonEnd},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			fixture := newRescheduleFixture(t)
			target := row.room(fixture)
			var moved bookingView
			fixture.instance.Reschedule(t, fixture.alice, fixture.booked.ID, target.ID, row.slotStart).RequireStatus(t, http.StatusOK).Decode(t, &moved)
			if moved.RoomID != target.ID || moved.RoomName != target.Name || moved.SlotStart != row.slotStart || moved.SlotEnd != row.slotEnd || moved.Status != "confirmed" {
				t.Errorf("moved booking %+v, want room %d %s at %s to %s", moved, target.ID, target.Name, row.slotStart, row.slotEnd)
			}
		})
	}
}

func TestRescheduleIntoTheSameSlotIsSameSlot(t *testing.T) {
	fixture := newRescheduleFixture(t)
	fixture.instance.Reschedule(t, fixture.alice, fixture.booked.ID, fixture.hall.ID, tuesdaySlotStart).RequireProblem(t, unprocessableStatus, sameSlotCode)
}
