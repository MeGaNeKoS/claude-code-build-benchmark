package waitlist_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"roombooking/tests/harness"
)

const (
	raceWaiterCount = 4
	raceSeats       = 3
)

func TestCancelWithoutWaitersWritesNoEntry(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 1, officeHours())
	alice := signedInMember(t, instance, aliceEmail)
	booked := bookSlot(t, instance, alice, hall.ID, tuesdayTenStart)
	before := instance.WaitlistEntryCount(t)
	instance.CancelBooking(t, alice, booked.ID).RequireStatus(t, http.StatusOK)
	if after := instance.WaitlistEntryCount(t); after != before {
		t.Errorf("waitlist entries %d after cancel, want %d", after, before)
	}
	if taken := seatsTakenAt(t, instance, alice, hall.ID, promotionDate, tuesdayTenStart); taken != 0 {
		t.Errorf("hall seats taken %d at 10:00, want 0", taken)
	}
}

func TestRefusedCancelPromotesNobody(t *testing.T) {
	fixture := newHallWithWaiters(t, 1)
	instance := fixture.instance
	instance.CancelBooking(t, fixture.second, fixture.booked.ID).RequireProblem(t, http.StatusNotFound, bookingNotFoundCode)
	rows := instance.WaitlistRowsAt(t, fixture.hall.ID, mustParseInstant(t, tuesdayTenStart))
	if len(rows) != 2 || rows[0].Status != waitingStatus || rows[1].Status != waitingStatus || rows[0].EndedAt != nil || rows[1].EndedAt != nil {
		t.Errorf("entry rows %+v, want both waiting with ended_at NULL", rows)
	}
	if held := myBookings(t, instance, fixture.first); len(held) != 0 {
		t.Errorf("first waiter bookings %+v, want none", held)
	}
}

func TestConcurrentCancelsPromoteTheThreeEarliestWaiters(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, raceSeats, officeHours())
	holders := make([]string, raceSeats)
	for index := range holders {
		holders[index] = signedInMember(t, instance, fmt.Sprintf("holder%d@example.test", index))
	}
	waiters := make([]string, raceWaiterCount)
	for index := range waiters {
		waiters[index] = signedInMember(t, instance, fmt.Sprintf("waiter%d@example.test", index))
	}
	for round := range raceRounds {
		slotStart := fmt.Sprintf("2027-01-05T%02d:00:00+01:00", officeOpenHour+round)
		bookings := make([]bookingRef, raceSeats)
		for index, holder := range holders {
			bookings[index] = bookSlot(t, instance, holder, hall.ID, slotStart)
		}
		for _, waiter := range waiters {
			joinAfterMinute(t, instance, waiter, hall.ID, slotStart)
		}
		requests := make([]harness.Request, raceSeats)
		for index, holder := range holders {
			requests[index] = cancelRequest(holder, bookings[index].ID)
		}
		for index, response := range sendAtOnce(t, instance, requests) {
			if response.Status != http.StatusOK {
				t.Errorf("round %d cancel %d status %d, want 200", round, index, response.Status)
			}
		}
		for index := range raceSeats {
			if won, ok := bookingAt(t, instance, waiters[index], slotStart); !ok || won.Status != "confirmed" || won.RoomID != hall.ID {
				t.Errorf("round %d waiter %d booking %+v found %v, want one confirmed Hall booking", round, index, won, ok)
			}
		}
		if _, ok := bookingAt(t, instance, waiters[raceSeats], slotStart); ok {
			t.Errorf("round %d fourth waiter holds a booking, want none", round)
		}
		rows := instance.WaitlistRowsAt(t, hall.ID, mustParseInstant(t, slotStart))
		if len(rows) != raceWaiterCount || rows[raceSeats].Status != waitingStatus || rows[raceSeats].EndedAt != nil {
			t.Errorf("round %d entry rows %+v, want three promoted then one waiting", round, rows)
		}
		if listed := entrySlotStarts(myEntries(t, instance, waiters[raceSeats])); !slices.Contains(listed, slotStart) {
			t.Errorf("round %d fourth waiter lists %v, want it to include %s", round, listed, slotStart)
		}
		if confirmed := instance.ConfirmedBookingsAt(t, hall.ID, mustParseInstant(t, slotStart)); confirmed != raceSeats {
			t.Errorf("round %d confirmed bookings %d, want %d", round, confirmed, raceSeats)
		}
		if taken := seatsTakenAt(t, instance, holders[0], hall.ID, promotionDate, slotStart); taken != raceSeats {
			t.Errorf("round %d seats taken %d, want %d", round, taken, raceSeats)
		}
	}
}
