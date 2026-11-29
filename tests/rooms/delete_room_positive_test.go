package rooms

import (
	"net/http"
	"testing"
	"time"

	"roombooking/tests/testapp"
)

const (
	deletedRoomName      = "Board room"
	keptRoomName         = "Keep room"
	deleteDayPath        = "2026-01-02"
	deleteSlotDay        = "2026-01-02T10:00:00Z"
	deleteStartedSlot    = "2026-01-01T10:00:00Z"
	deleteCancelledSlot  = "2026-01-02T15:00:00Z"
	midStartedSlotHour   = 10
	midStartedSlotMinute = 30
)

func TestAdminDeletesARoomAndItDisappears(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	baseURL := program.Server.URL
	admin := testapp.AdminToken(t, baseURL)
	member := testapp.MemberToken(t, baseURL, "member@example.com")
	kept := decodeRoom(t, createRoom(t, baseURL, admin, roomBody(t, keptRoomName, 8, nil))).ID
	deleted := decodeRoom(t, createRoom(t, baseURL, admin, roomBody(t, deletedRoomName, 8, nil))).ID
	id := roomIDText(deleted)

	got := deleteRoom(t, baseURL, admin, id)

	if got.status != http.StatusNoContent {
		t.Fatalf("delete room: status = %d, want %d; body %s", got.status, http.StatusNoContent, got.body)
	}
	listed := decodeRooms(t, listRooms(t, baseURL, admin))
	if len(listed) != 1 || listed[0].ID != kept {
		t.Errorf("rooms after delete = %v, want only %q", roomNames(listed), keptRoomName)
	}
	requireProblem(t, getRoom(t, baseURL, admin, id), http.StatusNotFound, roomNotFoundCode)
	requireProblem(t, send(t, http.MethodGet, baseURL+roomsPath+"/"+id+"/days/"+deleteDayPath, admin, nil), http.StatusNotFound, roomNotFoundCode)
	requireProblem(t, bookSlot(t, baseURL, member, deleted, deleteSlotDay), http.StatusNotFound, roomNotFoundCode)
	requireProblem(t, putRoom(t, baseURL, admin, id, roomBody(t, "Edited", 5, nil)), http.StatusNotFound, roomNotFoundCode)
	if recreated := createRoom(t, baseURL, admin, roomBody(t, deletedRoomName, 8, nil)); recreated.status != http.StatusCreated {
		t.Fatalf("create room with a deleted room's name: status = %d, want %d; body %s", recreated.status, http.StatusCreated, recreated.body)
	}
}

func TestDeleteAllowsCancelledAndStartedBookings(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	baseURL := program.Server.URL
	admin := testapp.AdminToken(t, baseURL)
	member := testapp.MemberToken(t, baseURL, "member@example.com")
	id := decodeRoom(t, createRoom(t, baseURL, admin, roomBody(t, deletedRoomName, 8, nil))).ID
	bookedSlot(t, baseURL, member, id, deleteStartedSlot)
	cancelled := bookedSlot(t, baseURL, member, id, deleteCancelledSlot)
	if got := cancelBooking(t, baseURL, member, cancelled.ID); got.status != http.StatusOK {
		t.Fatalf("cancel booking: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}
	program.Clock.Set(time.Date(2026, time.January, 1, midStartedSlotHour, midStartedSlotMinute, 0, 0, time.UTC))

	got := deleteRoom(t, baseURL, admin, roomIDText(id))

	if got.status != http.StatusNoContent {
		t.Fatalf("delete room with only a cancelled and a started booking: status = %d, want %d; body %s", got.status, http.StatusNoContent, got.body)
	}
}

func TestDeletedRoomKeepsItsPastBookingsInTheOwnersList(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	baseURL := program.Server.URL
	admin := testapp.AdminToken(t, baseURL)
	member := testapp.MemberToken(t, baseURL, "member@example.com")
	id := decodeRoom(t, createRoom(t, baseURL, admin, roomBody(t, deletedRoomName, 8, nil))).ID
	booked := bookedSlot(t, baseURL, member, id, deleteStartedSlot)
	program.Clock.Set(time.Date(2026, time.January, 1, midStartedSlotHour, midStartedSlotMinute, 0, 0, time.UTC))
	if got := deleteRoom(t, baseURL, admin, roomIDText(id)); got.status != http.StatusNoContent {
		t.Fatalf("delete room: status = %d, want %d; body %s", got.status, http.StatusNoContent, got.body)
	}

	listed := listOwnBookings(t, baseURL, member)

	var found *ownBookingReply
	for index := range listed.Bookings {
		if listed.Bookings[index].ID == booked.ID {
			found = &listed.Bookings[index]
		}
	}
	if found == nil {
		t.Fatalf("own bookings = %+v, want booking %d of the deleted room", listed.Bookings, booked.ID)
	}
	if found.RoomName != deletedRoomName || found.Status != "confirmed" {
		t.Errorf("own booking = %+v, want room name %q and status confirmed", *found, deletedRoomName)
	}
}
