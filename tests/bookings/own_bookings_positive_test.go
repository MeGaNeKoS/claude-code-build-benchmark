package bookings

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"roombooking/tests/testapp"
)

func TestOwnBookingsAreOrderedByStartThenID(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startedProgram(t, testapp.Options{})
	member := testapp.MemberToken(t, baseURL, "member@example.com")
	roomA := createRoom(t, baseURL, admin, "Room A", 4, hoursEveryDay(openHour, closeHour))
	roomB := createRoom(t, baseURL, admin, "Room B", 4, hoursEveryDay(openHour, closeHour))
	late := decodeBooking(t, bookRoom(t, baseURL, member, roomA, "2026-01-02T12:00:00Z"))
	early := decodeBooking(t, bookRoom(t, baseURL, member, roomB, "2026-01-02T09:00:00Z"))
	middle := decodeBooking(t, bookRoom(t, baseURL, member, roomA, "2026-01-02T10:00:00Z"))
	want := []ownBookingReply{
		{ID: early.ID, RoomID: roomB, RoomName: "Room B", Start: "2026-01-02T09:00:00Z", End: "2026-01-02T10:00:00Z", Status: bookingStatusKept, CreatedAt: "2026-01-01T09:00:00Z"},
		{ID: middle.ID, RoomID: roomA, RoomName: "Room A", Start: "2026-01-02T10:00:00Z", End: "2026-01-02T11:00:00Z", Status: bookingStatusKept, CreatedAt: "2026-01-01T09:00:00Z"},
		{ID: late.ID, RoomID: roomA, RoomName: "Room A", Start: "2026-01-02T12:00:00Z", End: "2026-01-02T13:00:00Z", Status: bookingStatusKept, CreatedAt: "2026-01-01T09:00:00Z"},
	}

	listed := listOwnBookings(t, baseURL, member)

	if !reflect.DeepEqual(listed.Bookings, want) {
		t.Fatalf("own bookings = %+v, want %+v", listed.Bookings, want)
	}
}

func TestBookingInDeletedRoomKeepsItsName(t *testing.T) {
	t.Parallel()
	program, baseURL, admin := startedProgram(t, testapp.Options{})
	member := testapp.MemberToken(t, baseURL, "member@example.com")
	roomID := createRoom(t, baseURL, admin, "Old room", 4, hoursEveryDay(openHour, closeHour))
	booked := decodeBooking(t, bookRoom(t, baseURL, member, roomID, slotStart))
	execStatement(t, program.DatabasePath, "UPDATE rooms SET deleted_at = ? WHERE id = ?", program.Clock.Now().Unix(), roomID)

	listed := listOwnBookings(t, baseURL, member)

	if len(listed.Bookings) != 1 {
		t.Fatalf("own bookings = %+v, want one booking", listed.Bookings)
	}
	if listed.Bookings[0].ID != booked.ID || listed.Bookings[0].RoomName != "Old room" {
		t.Errorf("own booking = %+v, want id %d in room Old room", listed.Bookings[0], booked.ID)
	}
}

func TestOwnBookingsEmptyListIsAnArray(t *testing.T) {
	t.Parallel()
	_, baseURL, _ := startedProgram(t, testapp.Options{})
	member := testapp.MemberToken(t, baseURL, "member@example.com")

	got := send(t, http.MethodGet, baseURL+ownBookingsPath, member, nil)

	if got.status != http.StatusOK {
		t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(got.body, &fields); err != nil {
		t.Fatalf("decode %s: %v", got.body, err)
	}
	if bookings := string(fields["bookings"]); bookings != "[]" {
		t.Errorf("bookings = %s, want []", bookings)
	}
}
