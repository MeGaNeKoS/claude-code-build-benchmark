package bookings

import (
	"fmt"
	"net/http"
	"reflect"
	"testing"
	"time"

	"roombooking/tests/testapp"
)

func TestMemberBooksAnHourAndSeesEveryField(t *testing.T) {
	t.Parallel()
	program, baseURL, admin := startedProgram(t, testapp.Options{})
	member := testapp.MemberToken(t, baseURL, "member@example.com")
	roomID := createRoom(t, baseURL, admin, "Board room", 4, hoursEveryDay(openHour, closeHour))

	got := bookRoom(t, baseURL, member, roomID, slotStart)

	if got.status != http.StatusCreated {
		t.Fatalf("book: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}
	booked := decodeBooking(t, got)
	if booked.ID <= 0 {
		t.Errorf("booking id = %d, want a positive id", booked.ID)
	}
	if booked.RoomID != roomID {
		t.Errorf("room_id = %d, want %d", booked.RoomID, roomID)
	}
	if booked.Start != "2026-01-02T10:00:00Z" {
		t.Errorf("start = %q, want 2026-01-02T10:00:00Z", booked.Start)
	}
	if booked.End != "2026-01-02T11:00:00Z" {
		t.Errorf("end = %q, want 2026-01-02T11:00:00Z", booked.End)
	}
	if booked.Status != bookingStatusKept {
		t.Errorf("status = %q, want %q", booked.Status, bookingStatusKept)
	}
	if booked.CreatedAt != "2026-01-01T09:00:00Z" {
		t.Errorf("created_at = %q, want the clock's 2026-01-01T09:00:00Z", booked.CreatedAt)
	}
	if rows := countRows(t, program.DatabasePath, "SELECT COUNT(*) FROM bookings WHERE room_id = ?", roomID); rows != 1 {
		t.Errorf("stored bookings = %d, want 1", rows)
	}
}

func TestBookingEdgesAreAccepted(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		start string
	}{
		{"start exactly 720 hours ahead", "2026-01-31T09:00:00Z"},
		{"start at the last opening hour", "2026-01-02T17:00:00Z"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, baseURL, admin := startedProgram(t, testapp.Options{})
			member := testapp.MemberToken(t, baseURL, "member@example.com")
			roomID := createRoom(t, baseURL, admin, "Edge room", 4, hoursEveryDay(openHour, closeHour))

			got := bookRoom(t, baseURL, member, roomID, tc.start)

			if got.status != http.StatusCreated {
				t.Fatalf("book %s: status = %d, want %d; body %s", tc.start, got.status, http.StatusCreated, got.body)
			}
		})
	}
}

func TestFallBackHourHoldsTwoSlots(t *testing.T) {
	t.Parallel()
	newYork := loadZone(t, newYorkZone)
	_, baseURL, admin := startedProgram(t, testapp.Options{
		Location: newYork,
		Clock:    testapp.NewClock(time.Date(2026, time.October, 20, 12, 0, 0, 0, time.UTC)),
	})
	member := testapp.MemberToken(t, baseURL, "member@example.com")
	roomID := createRoom(t, baseURL, admin, "Fall room", 4, hoursEveryDay(0, fullDayClose))

	first := bookRoom(t, baseURL, member, roomID, "2026-11-01T01:00:00-04:00")
	second := bookRoom(t, baseURL, member, roomID, "2026-11-01T01:00:00-05:00")

	if first.status != http.StatusCreated {
		t.Fatalf("first 01:00 (EDT): status = %d, want %d; body %s", first.status, http.StatusCreated, first.body)
	}
	if second.status != http.StatusCreated {
		t.Fatalf("second 01:00 (EST): status = %d, want %d; body %s", second.status, http.StatusCreated, second.body)
	}
	firstBooked := decodeBooking(t, first)
	if firstBooked.Start != "2026-11-01T01:00:00-04:00" || firstBooked.End != "2026-11-01T01:00:00-05:00" {
		t.Errorf("first slot = %s to %s, want 01:00-04:00 to 01:00-05:00", firstBooked.Start, firstBooked.End)
	}
	secondBooked := decodeBooking(t, second)
	if secondBooked.Start != "2026-11-01T01:00:00-05:00" || secondBooked.End != "2026-11-01T02:00:00-05:00" {
		t.Errorf("second slot = %s to %s, want 01:00-05:00 to 02:00-05:00", secondBooked.Start, secondBooked.End)
	}
}

func TestSpringForwardBooksTheRealHour(t *testing.T) {
	t.Parallel()
	newYork := loadZone(t, newYorkZone)
	_, baseURL, admin := startedProgram(t, testapp.Options{
		Location: newYork,
		Clock:    testapp.NewClock(time.Date(2026, time.February, 20, 12, 0, 0, 0, time.UTC)),
	})
	member := testapp.MemberToken(t, baseURL, "member@example.com")
	roomID := createRoom(t, baseURL, admin, "Spring room", 4, hoursEveryDay(0, fullDayClose))

	got := bookRoom(t, baseURL, member, roomID, "2026-03-08T02:00:00-05:00")

	if got.status != http.StatusCreated {
		t.Fatalf("book 02:00 EST: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}
	booked := decodeBooking(t, got)
	if booked.Start != "2026-03-08T03:00:00-04:00" {
		t.Errorf("start = %q, want 2026-03-08T03:00:00-04:00", booked.Start)
	}
	if booked.End != "2026-03-08T04:00:00-04:00" {
		t.Errorf("end = %q, want 2026-03-08T04:00:00-04:00", booked.End)
	}
}

func TestConcurrentBookingsNeverOverfillASlot(t *testing.T) {
	t.Parallel()
	const seats = 2
	const people = 7
	program, baseURL, admin := startedProgram(t, testapp.Options{})
	roomID := createRoom(t, baseURL, admin, "Two seats", seats, hoursEveryDay(openHour, closeHour))
	requests := make([]concurrentRequest, people)
	for index := range requests {
		token := testapp.MemberToken(t, baseURL, fmt.Sprintf("person%d@example.com", index))
		requests[index] = concurrentRequest{token: token, path: bookingsPath, body: marshal(t, bookingBody(roomID, slotStart))}
	}

	replies := bookTogether(t, baseURL, requests)

	want := map[string]int{createdOutcome: seats, slotFullCode: people - seats}
	if got := outcomes(t, replies); !reflect.DeepEqual(got, want) {
		t.Errorf("outcomes = %v, want %v", got, want)
	}
	if rows := countRows(t, program.DatabasePath, "SELECT COUNT(*) FROM bookings WHERE room_id = ?", roomID); rows != seats {
		t.Errorf("stored bookings = %d, want %d", rows, seats)
	}
}

func TestConcurrentBookingsGiveOnePersonOneSeatPerHour(t *testing.T) {
	t.Parallel()
	const rooms = 5
	program, baseURL, admin := startedProgram(t, testapp.Options{})
	member := testapp.MemberToken(t, baseURL, "member@example.com")
	requests := make([]concurrentRequest, rooms)
	for index := range requests {
		roomID := createRoom(t, baseURL, admin, fmt.Sprintf("Room %d", index), 10, hoursEveryDay(openHour, closeHour))
		requests[index] = concurrentRequest{token: member, path: bookingsPath, body: marshal(t, bookingBody(roomID, slotStart))}
	}

	replies := bookTogether(t, baseURL, requests)

	want := map[string]int{createdOutcome: 1, alreadyBookedCode: rooms - 1}
	if got := outcomes(t, replies); !reflect.DeepEqual(got, want) {
		t.Errorf("outcomes = %v, want %v", got, want)
	}
	if rows := countRows(t, program.DatabasePath, "SELECT COUNT(*) FROM bookings"); rows != 1 {
		t.Errorf("stored bookings = %d, want 1", rows)
	}
}
