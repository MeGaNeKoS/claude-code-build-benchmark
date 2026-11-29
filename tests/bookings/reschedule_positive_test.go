package bookings

import (
	"fmt"
	"net/http"
	"reflect"
	"testing"

	"roombooking/tests/testapp"
)

const (
	rescheduledStart = "2026-01-02T11:00:00Z"
	slotDate         = "2026-01-02"
)

func TestOwnerReschedulesIntoAnotherRoomAndSlot(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startedProgram(t, testapp.Options{})
	member := testapp.MemberToken(t, baseURL, "member@example.com")
	fromRoom := createRoom(t, baseURL, admin, "From room", 1, hoursEveryDay(openHour, closeHour))
	toRoom := createRoom(t, baseURL, admin, "To room", 1, hoursEveryDay(openHour, closeHour))
	original := decodeBooking(t, bookRoom(t, baseURL, member, fromRoom, slotStart))

	got := rescheduleBooking(t, baseURL, member, original.ID, marshal(t, bookingBody(toRoom, rescheduledStart)))

	if got.status != http.StatusOK {
		t.Fatalf("reschedule: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}
	moved := decodeBooking(t, got)
	if moved.ID != original.ID {
		t.Errorf("id = %d, want %d", moved.ID, original.ID)
	}
	if moved.CreatedAt != original.CreatedAt {
		t.Errorf("created_at = %q, want %q", moved.CreatedAt, original.CreatedAt)
	}
	if moved.RoomID != toRoom {
		t.Errorf("room_id = %d, want %d", moved.RoomID, toRoom)
	}
	if moved.Start != rescheduledStart || moved.End != "2026-01-02T12:00:00Z" {
		t.Errorf("slot = %s to %s, want 11:00 to 12:00 on 2026-01-02", moved.Start, moved.End)
	}
	if moved.Status != bookingStatusKept {
		t.Errorf("status = %q, want %q", moved.Status, bookingStatusKept)
	}
	if seats := seatsTakenAt(t, baseURL, member, fromRoom, slotDate, slotStart); seats != 0 {
		t.Errorf("old slot seats taken = %d, want 0", seats)
	}
	if seats := seatsTakenAt(t, baseURL, member, toRoom, slotDate, rescheduledStart); seats != 1 {
		t.Errorf("new slot seats taken = %d, want 1", seats)
	}
	listed := listOwnBookings(t, baseURL, member)
	if len(listed.Bookings) != 1 || listed.Bookings[0].Start != rescheduledStart {
		t.Errorf("own bookings = %+v, want one booking starting %s", listed.Bookings, rescheduledStart)
	}
}

func TestRescheduleToAnotherRoomInTheSameHourIsAccepted(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startedProgram(t, testapp.Options{})
	member := testapp.MemberToken(t, baseURL, "member@example.com")
	fromRoom := createRoom(t, baseURL, admin, "From room", 1, hoursEveryDay(openHour, closeHour))
	toRoom := createRoom(t, baseURL, admin, "To room", 1, hoursEveryDay(openHour, closeHour))
	original := decodeBooking(t, bookRoom(t, baseURL, member, fromRoom, slotStart))

	got := rescheduleBooking(t, baseURL, member, original.ID, marshal(t, bookingBody(toRoom, slotStart)))

	if got.status != http.StatusOK {
		t.Fatalf("reschedule: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}
	if moved := decodeBooking(t, got); moved.RoomID != toRoom || moved.Start != slotStart {
		t.Errorf("moved to room %d at %s, want room %d at %s", moved.RoomID, moved.Start, toRoom, slotStart)
	}
}

func TestConcurrentReschedulesTakeTheLastSeatOnce(t *testing.T) {
	t.Parallel()
	const movers = 2
	_, baseURL, admin := startedProgram(t, testapp.Options{})
	holder := testapp.MemberToken(t, baseURL, "holder@example.com")
	target := createRoom(t, baseURL, admin, "Last seat", 2, hoursEveryDay(openHour, closeHour))
	source := createRoom(t, baseURL, admin, "Source", 10, hoursEveryDay(openHour, closeHour))
	if got := bookRoom(t, baseURL, holder, target, rescheduledStart); got.status != http.StatusCreated {
		t.Fatalf("holder book: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}
	requests := make([]concurrentRequest, movers)
	for index := range requests {
		token := testapp.MemberToken(t, baseURL, fmt.Sprintf("mover%d@example.com", index))
		booked := decodeBooking(t, bookRoom(t, baseURL, token, source, slotStart))
		requests[index] = concurrentRequest{
			token: token,
			path:  reschedulePath(booked.ID),
			body:  marshal(t, bookingBody(target, rescheduledStart)),
		}
	}

	replies := bookTogether(t, baseURL, requests)

	want := map[string]int{createdOutcome: 1, slotFullCode: movers - 1}
	if got := outcomes(t, replies); !reflect.DeepEqual(got, want) {
		t.Errorf("outcomes = %v, want %v", got, want)
	}
	if seats := seatsTakenAt(t, baseURL, holder, target, slotDate, rescheduledStart); seats != 2 {
		t.Errorf("seats taken = %d, want 2", seats)
	}
}
