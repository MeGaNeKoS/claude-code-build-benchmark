package waitlist_test

import (
	"net/http"
	"reflect"
	"testing"
	"time"

	"roombooking/tests/harness"
)

const (
	cancelClockAfterWaiters = "2027-01-04T08:07:00+01:00"
	promotionDate           = "2027-01-05"
	tuesdayTwelveStart      = "2027-01-05T12:00:00+01:00"
	tuesdayTwelveEnd        = "2027-01-05T13:00:00+01:00"
)

type promotionFixture struct {
	instance *harness.Instance
	hall     roomView
	shop     roomView
	alice    string
	booked   bookingRef
	first    string
	second   string
}

func joinAfterMinute(t *testing.T, instance *harness.Instance, token string, roomID int64, slotStart string) entryView {
	t.Helper()
	instance.Clock.Advance(time.Minute)
	return joinSlot(t, instance, token, roomID, slotStart)
}

func newHallWithWaiters(t *testing.T, shopCapacity int) promotionFixture {
	t.Helper()
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 1, officeHours())
	shop := createRoom(t, instance, shopName, shopCapacity, officeHours())
	alice := signedInMember(t, instance, aliceEmail)
	first := signedInMember(t, instance, bobEmail)
	second := signedInMember(t, instance, carolEmail)
	booked := bookSlot(t, instance, alice, hall.ID, tuesdayTenStart)
	joinAfterMinute(t, instance, first, hall.ID, tuesdayTenStart)
	joinAfterMinute(t, instance, second, hall.ID, tuesdayTenStart)
	return promotionFixture{instance: instance, hall: hall, shop: shop, alice: alice, booked: booked, first: first, second: second}
}

func TestCancelPromotesTheEarliestWaiter(t *testing.T) {
	fixture := newHallWithWaiters(t, 1)
	instance := fixture.instance
	instance.Clock.Advance(5 * time.Minute)
	instance.CancelBooking(t, fixture.alice, fixture.booked.ID).RequireStatus(t, http.StatusOK)
	if got := instance.Clock.Now().Format(time.RFC3339); got != cancelClockAfterWaiters {
		t.Fatalf("clock %s, want %s", got, cancelClockAfterWaiters)
	}
	won, ok := bookingAt(t, instance, fixture.first, tuesdayTenStart)
	if !ok || won.RoomID != fixture.hall.ID || won.Status != "confirmed" || won.CreatedAt != cancelClockAfterWaiters {
		t.Errorf("first waiter booking %+v found %v, want confirmed Hall booking created %s", won, ok, cancelClockAfterWaiters)
	}
	if listed := myEntries(t, instance, fixture.first); len(listed) != 0 {
		t.Errorf("first waiter lists %+v, want no entries", listed)
	}
	rows := instance.WaitlistRowsAt(t, fixture.hall.ID, mustParseInstant(t, tuesdayTenStart))
	if len(rows) != 2 || rows[0].Status != promotedStatus || rows[0].EndedAt == nil || *rows[0].EndedAt != instance.Clock.Now().Unix() {
		t.Errorf("entry rows %+v, want first promoted with ended_at at the clock", rows)
	}
	if len(rows) == 2 && rows[1].Status != waitingStatus {
		t.Errorf("second entry row %+v, want waiting", rows[1])
	}
	if listed := entrySlotStarts(myEntries(t, instance, fixture.second)); !reflect.DeepEqual(listed, []string{tuesdayTenStart}) {
		t.Errorf("second waiter lists %v, want [%s]", listed, tuesdayTenStart)
	}
	if taken := seatsTakenAt(t, instance, fixture.alice, fixture.hall.ID, promotionDate, tuesdayTenStart); taken != 1 {
		t.Errorf("hall seats taken %d at 10:00, want 1", taken)
	}
}

func TestRescheduleHandsTheHourToTheWaiter(t *testing.T) {
	rows := []struct {
		name      string
		target    func(fixture promotionFixture) roomView
		slotStart string
		slotEnd   string
	}{
		{name: "into another room at the same hour", target: func(fixture promotionFixture) roomView { return fixture.shop }, slotStart: tuesdayTenStart, slotEnd: tuesdayTenEnd},
		{name: "into the same room at 12:00", target: func(fixture promotionFixture) roomView { return fixture.hall }, slotStart: tuesdayTwelveStart, slotEnd: tuesdayTwelveEnd},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			fixture := newHallWithWaiters(t, 1)
			instance := fixture.instance
			target := row.target(fixture)
			var moved bookingView
			instance.Reschedule(t, fixture.alice, fixture.booked.ID, target.ID, row.slotStart).RequireStatus(t, http.StatusOK).Decode(t, &moved)
			if moved.ID != fixture.booked.ID || moved.RoomID != target.ID || moved.SlotStart != row.slotStart || moved.SlotEnd != row.slotEnd || moved.Status != "confirmed" {
				t.Errorf("moved booking %+v, want id %d in room %d at %s", moved, fixture.booked.ID, target.ID, row.slotStart)
			}
			won, ok := bookingAt(t, instance, fixture.first, tuesdayTenStart)
			if !ok || won.RoomID != fixture.hall.ID || won.Status != "confirmed" {
				t.Errorf("first waiter booking %+v found %v, want confirmed Hall booking at 10:00", won, ok)
			}
			rowsAtHall := instance.WaitlistRowsAt(t, fixture.hall.ID, mustParseInstant(t, tuesdayTenStart))
			if len(rowsAtHall) == 0 || rowsAtHall[0].Status != promotedStatus {
				t.Errorf("Hall 10:00 entry rows %+v, want the first promoted", rowsAtHall)
			}
		})
	}
}

func TestSkippedWaiterIsLeftOutAndTheNextPromoted(t *testing.T) {
	fixture := newHallWithWaiters(t, 1)
	instance := fixture.instance
	bookSlot(t, instance, fixture.first, fixture.shop.ID, tuesdayTenStart)
	instance.CancelBooking(t, fixture.alice, fixture.booked.ID).RequireStatus(t, http.StatusOK)
	rows := instance.WaitlistRowsAt(t, fixture.hall.ID, mustParseInstant(t, tuesdayTenStart))
	if len(rows) != 2 || rows[0].Status != skippedStatus || rows[0].EndedAt == nil || rows[1].Status != promotedStatus {
		t.Fatalf("entry rows %+v, want first skipped with ended_at and second promoted", rows)
	}
	firstBookings := myBookings(t, instance, fixture.first)
	if len(firstBookings) != 1 || firstBookings[0].RoomID != fixture.shop.ID {
		t.Errorf("first waiter bookings %+v, want only its Shop booking", firstBookings)
	}
	if won, ok := bookingAt(t, instance, fixture.second, tuesdayTenStart); !ok || won.RoomID != fixture.hall.ID {
		t.Errorf("second waiter booking %+v found %v, want the Hall booking", won, ok)
	}
}

func TestAllWaitersSkippedLeavesTheSeatFreeForANewBooking(t *testing.T) {
	fixture := newHallWithWaiters(t, 2)
	instance := fixture.instance
	bookSlot(t, instance, fixture.first, fixture.shop.ID, tuesdayTenStart)
	bookSlot(t, instance, fixture.second, fixture.shop.ID, tuesdayTenStart)
	instance.CancelBooking(t, fixture.alice, fixture.booked.ID).RequireStatus(t, http.StatusOK)
	rows := instance.WaitlistRowsAt(t, fixture.hall.ID, mustParseInstant(t, tuesdayTenStart))
	if len(rows) != 2 || rows[0].Status != skippedStatus || rows[1].Status != skippedStatus || rows[0].EndedAt == nil || rows[1].EndedAt == nil {
		t.Errorf("entry rows %+v, want both skipped with ended_at", rows)
	}
	if taken := seatsTakenAt(t, instance, fixture.alice, fixture.hall.ID, promotionDate, tuesdayTenStart); taken != 0 {
		t.Errorf("hall seats taken %d at 10:00, want 0", taken)
	}
	dave := signedInMember(t, instance, daveEmail)
	bookSlot(t, instance, dave, fixture.hall.ID, tuesdayTenStart)
}

func TestTwoRoomsAtOneHourPromoteOnlyTheRoomThatFrees(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 1, officeHours())
	shop := createRoom(t, instance, shopName, 1, officeHours())
	alice := signedInMember(t, instance, aliceEmail)
	bob := signedInMember(t, instance, bobEmail)
	waiter := signedInMember(t, instance, carolEmail)
	hallBooking := bookSlot(t, instance, alice, hall.ID, tuesdayTenStart)
	shopBooking := bookSlot(t, instance, bob, shop.ID, tuesdayTenStart)
	joinSlot(t, instance, waiter, hall.ID, tuesdayTenStart)
	joinSlot(t, instance, waiter, shop.ID, tuesdayTenStart)
	instance.CancelBooking(t, alice, hallBooking.ID).RequireStatus(t, http.StatusOK)
	hallRows := instance.WaitlistRowsAt(t, hall.ID, mustParseInstant(t, tuesdayTenStart))
	if len(hallRows) != 1 || hallRows[0].Status != promotedStatus {
		t.Fatalf("Hall rows %+v, want the waiter promoted", hallRows)
	}
	instance.CancelBooking(t, bob, shopBooking.ID).RequireStatus(t, http.StatusOK)
	shopRows := instance.WaitlistRowsAt(t, shop.ID, mustParseInstant(t, tuesdayTenStart))
	if len(shopRows) != 1 || shopRows[0].Status != skippedStatus {
		t.Errorf("Shop rows %+v, want the waiter skipped", shopRows)
	}
	if held := myBookings(t, instance, waiter); len(held) != 1 || held[0].RoomID != hall.ID {
		t.Errorf("waiter bookings %+v, want only the Hall booking", held)
	}
}

func TestPromotedWaiterCancellingDoesNotRepromote(t *testing.T) {
	fixture := newHallWithWaiters(t, 1)
	instance := fixture.instance
	instance.CancelBooking(t, fixture.alice, fixture.booked.ID).RequireStatus(t, http.StatusOK)
	before := instance.WaitlistRowsAt(t, fixture.hall.ID, mustParseInstant(t, tuesdayTenStart))
	won, ok := bookingAt(t, instance, fixture.first, tuesdayTenStart)
	if !ok {
		t.Fatalf("first waiter holds no booking at 10:00")
	}
	instance.Clock.Advance(time.Minute)
	instance.CancelBooking(t, fixture.first, won.ID).RequireStatus(t, http.StatusOK)
	after := instance.WaitlistRowsAt(t, fixture.hall.ID, mustParseInstant(t, tuesdayTenStart))
	if len(after) != 2 || after[0].Status != promotedStatus || after[0].EndedAt == nil || before[0].EndedAt == nil || *after[0].EndedAt != *before[0].EndedAt {
		t.Errorf("first entry after cancel %+v, want promoted with ended_at unchanged from %+v", after, before)
	}
	if _, held := bookingAt(t, instance, fixture.first, tuesdayTenStart); held {
		t.Errorf("first waiter still holds a booking at 10:00 after cancelling")
	}
	if after[1].Status != promotedStatus {
		t.Errorf("second entry %+v, want promoted", after[1])
	}
	if _, ok := bookingAt(t, instance, fixture.second, tuesdayTenStart); !ok {
		t.Errorf("second waiter holds no booking at 10:00")
	}
}
