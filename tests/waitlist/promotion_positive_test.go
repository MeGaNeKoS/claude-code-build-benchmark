package waitlist

import (
	"net/http"
	"strconv"
	"sync"
	"testing"
	"time"

	"roombooking/tests/testapp"
)

const sameDay = "2026-01-01"

type cancellation struct {
	token     string
	bookingID int64
}

func promotedBooking(t testing.TB, baseURL, token string, roomID int64, start string) ownBookingReply {
	t.Helper()
	for _, booked := range listOwnBookings(t, baseURL, token).Bookings {
		if booked.RoomID == roomID && booked.Start == start {
			return booked
		}
	}
	t.Fatalf("no booking in room %d at %s for this person", roomID, start)
	return ownBookingReply{}
}

func stillWaiting(t testing.TB, baseURL, token string, roomID int64, start string) bool {
	t.Helper()
	for _, entry := range decodeOwnWaitlist(t, listOwnWaitlist(t, baseURL, token)).Entries {
		if entry.RoomID == roomID && entry.Start == start {
			return true
		}
	}
	return false
}

func cancelAllAtOnce(t testing.TB, baseURL string, cancels []cancellation) []reply {
	t.Helper()
	replies := make([]reply, len(cancels))
	errs := make([]error, len(cancels))
	release := make(chan struct{})
	var wait sync.WaitGroup
	for index, cancel := range cancels {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-release
			replies[index], errs[index] = trySend(http.MethodPost, baseURL+bookingsPath+"/"+strconv.FormatInt(cancel.bookingID, 10)+"/cancel", cancel.token, nil)
		}()
	}
	close(release)
	wait.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatalf("concurrent cancel: %v", err)
		}
	}
	return replies
}

func TestCancelGivesTheSeatToTheEarliestWaiter(t *testing.T) {
	t.Parallel()
	program, baseURL, admin := startedProgram(t, testapp.Options{})
	roomID := createRoom(t, baseURL, admin, "One seat", 1, hoursEveryDay(openHour, closeHour))
	first := testapp.MemberToken(t, baseURL, "first@example.com")
	bookingID := bookingOf(t, baseURL, first, roomID, sameDaySlotStart)
	second := testapp.MemberToken(t, baseURL, "second@example.com")
	third := testapp.MemberToken(t, baseURL, "third@example.com")
	program.Clock.Set(time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC))
	if got := joinWaitlistFor(t, baseURL, second, roomID, sameDaySlotStart); got.status != http.StatusCreated {
		t.Fatalf("second join: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}
	program.Clock.Set(time.Date(2026, time.January, 1, 9, 10, 0, 0, time.UTC))
	if got := joinWaitlistFor(t, baseURL, third, roomID, sameDaySlotStart); got.status != http.StatusCreated {
		t.Fatalf("third join: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}
	program.Clock.Set(time.Date(2026, time.January, 1, 9, 20, 0, 0, time.UTC))

	if got := cancelBooking(t, baseURL, first, bookingID); got.status != http.StatusOK {
		t.Fatalf("cancel: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}

	promoted := promotedBooking(t, baseURL, second, roomID, sameDaySlotStart)
	if promoted.Status != "confirmed" {
		t.Errorf("promoted status = %q, want confirmed", promoted.Status)
	}
	if want := "2026-01-01T09:20:00Z"; promoted.CreatedAt != want {
		t.Errorf("promoted created_at = %q, want %q", promoted.CreatedAt, want)
	}
	if stillWaiting(t, baseURL, second, roomID, sameDaySlotStart) {
		t.Errorf("promoted waiter still listed on the waitlist")
	}
	if !stillWaiting(t, baseURL, third, roomID, sameDaySlotStart) {
		t.Errorf("second waiter no longer waits after one seat freed")
	}
	if taken := takenAt(t, baseURL, third, roomID, sameDay, sameDaySlotStart); taken != 1 {
		t.Errorf("seats taken = %d, want 1", taken)
	}
}

func TestRescheduleToAnotherRoomInTheHourPromotesTheOldRoomsWaiter(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startedProgram(t, testapp.Options{})
	oldRoom := createRoom(t, baseURL, admin, "Front", 1, hoursEveryDay(openHour, closeHour))
	newRoom := createRoom(t, baseURL, admin, "Back", 1, hoursEveryDay(openHour, closeHour))
	mover := testapp.MemberToken(t, baseURL, "mover@example.com")
	bookingID := bookingOf(t, baseURL, mover, oldRoom, sameDaySlotStart)
	waiter := testapp.MemberToken(t, baseURL, "waiter@example.com")
	if got := joinWaitlistFor(t, baseURL, waiter, oldRoom, sameDaySlotStart); got.status != http.StatusCreated {
		t.Fatalf("join: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}

	if got := rescheduleBooking(t, baseURL, mover, bookingID, newRoom, sameDaySlotStart); got.status != http.StatusOK {
		t.Fatalf("reschedule: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}

	if promoted := promotedBooking(t, baseURL, waiter, oldRoom, sameDaySlotStart); promoted.Status != "confirmed" {
		t.Errorf("promoted status = %q, want confirmed", promoted.Status)
	}
	if stillWaiting(t, baseURL, waiter, oldRoom, sameDaySlotStart) {
		t.Errorf("promoted waiter still listed on the waitlist")
	}
}

func TestRescheduleToAnotherHourPromotesTheWaiterInTheOldSlot(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startedProgram(t, testapp.Options{})
	roomID := createRoom(t, baseURL, admin, "Front", 1, hoursEveryDay(openHour, closeHour))
	mover := testapp.MemberToken(t, baseURL, "mover@example.com")
	bookingID := bookingOf(t, baseURL, mover, roomID, sameDaySlotStart)
	waiter := testapp.MemberToken(t, baseURL, "waiter@example.com")
	if got := joinWaitlistFor(t, baseURL, waiter, roomID, sameDaySlotStart); got.status != http.StatusCreated {
		t.Fatalf("join: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}

	if got := rescheduleBooking(t, baseURL, mover, bookingID, roomID, sameDayLaterStart); got.status != http.StatusOK {
		t.Fatalf("reschedule: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}

	if promoted := promotedBooking(t, baseURL, waiter, roomID, sameDaySlotStart); promoted.Status != "confirmed" {
		t.Errorf("promoted status = %q, want confirmed", promoted.Status)
	}
	if taken := takenAt(t, baseURL, waiter, roomID, sameDay, sameDaySlotStart); taken != 1 {
		t.Errorf("seats taken at the old slot = %d, want 1", taken)
	}
}

func TestWaiterHoldingThisHourElsewhereIsSkipped(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startedProgram(t, testapp.Options{})
	front := createRoom(t, baseURL, admin, "Front", 1, hoursEveryDay(openHour, closeHour))
	back := createRoom(t, baseURL, admin, "Back", 2, hoursEveryDay(openHour, closeHour))
	holder := testapp.MemberToken(t, baseURL, "holder@example.com")
	cancelledID := bookingOf(t, baseURL, holder, front, sameDaySlotStart)
	skipped := testapp.MemberToken(t, baseURL, "skipped@example.com")
	if got := joinWaitlistFor(t, baseURL, skipped, front, sameDaySlotStart); got.status != http.StatusCreated {
		t.Fatalf("skipped join: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}
	elsewhereID := bookingOf(t, baseURL, skipped, back, sameDaySlotStart)
	next := testapp.MemberToken(t, baseURL, "next@example.com")
	if got := joinWaitlistFor(t, baseURL, next, front, sameDaySlotStart); got.status != http.StatusCreated {
		t.Fatalf("next join: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}

	if got := cancelBooking(t, baseURL, holder, cancelledID); got.status != http.StatusOK {
		t.Fatalf("cancel: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}

	if promoted := promotedBooking(t, baseURL, next, front, sameDaySlotStart); promoted.Status != "confirmed" {
		t.Errorf("next waiter status = %q, want confirmed", promoted.Status)
	}
	if stillWaiting(t, baseURL, skipped, front, sameDaySlotStart) {
		t.Errorf("skipped waiter's entry was not dropped")
	}
	if kept := promotedBooking(t, baseURL, skipped, back, sameDaySlotStart); kept.ID != elsewhereID || kept.Status != "confirmed" {
		t.Errorf("skipped waiter's other booking = %+v, want confirmed booking %d", kept, elsewhereID)
	}
}

func TestSeatStaysFreeWhenEveryWaiterHoldsThisHourElsewhere(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startedProgram(t, testapp.Options{})
	front := createRoom(t, baseURL, admin, "Front", 1, hoursEveryDay(openHour, closeHour))
	back := createRoom(t, baseURL, admin, "Back", 2, hoursEveryDay(openHour, closeHour))
	holder := testapp.MemberToken(t, baseURL, "holder@example.com")
	cancelledID := bookingOf(t, baseURL, holder, front, sameDaySlotStart)
	only := testapp.MemberToken(t, baseURL, "only@example.com")
	if got := joinWaitlistFor(t, baseURL, only, front, sameDaySlotStart); got.status != http.StatusCreated {
		t.Fatalf("join: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}
	bookingOf(t, baseURL, only, back, sameDaySlotStart)

	if got := cancelBooking(t, baseURL, holder, cancelledID); got.status != http.StatusOK {
		t.Fatalf("cancel: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}

	if taken := takenAt(t, baseURL, only, front, sameDay, sameDaySlotStart); taken != 0 {
		t.Errorf("seats taken = %d, want 0", taken)
	}
	if stillWaiting(t, baseURL, only, front, sameDaySlotStart) {
		t.Errorf("skipped waiter's entry was not dropped")
	}
}

func TestConcurrentCancelsPromoteDistinctWaitersInOrder(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startedProgram(t, testapp.Options{})
	roomID := createRoom(t, baseURL, admin, "Three seats", 3, hoursEveryDay(openHour, closeHour))
	var cancels []cancellation
	for index := range 3 {
		holder := testapp.MemberToken(t, baseURL, "holder-"+strconv.Itoa(index)+"@example.com")
		cancels = append(cancels, cancellation{token: holder, bookingID: bookingOf(t, baseURL, holder, roomID, sameDaySlotStart)})
	}
	waiters := make([]string, 4)
	for index := range waiters {
		waiters[index] = testapp.MemberToken(t, baseURL, "waiter-"+strconv.Itoa(index)+"@example.com")
		if got := joinWaitlistFor(t, baseURL, waiters[index], roomID, sameDaySlotStart); got.status != http.StatusCreated {
			t.Fatalf("join %d: status = %d, want %d; body %s", index, got.status, http.StatusCreated, got.body)
		}
	}

	for _, got := range cancelAllAtOnce(t, baseURL, cancels) {
		if got.status != http.StatusOK {
			t.Errorf("cancel status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
		}
	}

	for index := range 3 {
		if promoted := promotedBooking(t, baseURL, waiters[index], roomID, sameDaySlotStart); promoted.Status != "confirmed" {
			t.Errorf("waiter %d status = %q, want confirmed", index, promoted.Status)
		}
	}
	if !stillWaiting(t, baseURL, waiters[3], roomID, sameDaySlotStart) {
		t.Errorf("fourth waiter no longer waits")
	}
	if taken := takenAt(t, baseURL, waiters[3], roomID, sameDay, sameDaySlotStart); taken != 3 {
		t.Errorf("seats taken = %d, want 3", taken)
	}
}
