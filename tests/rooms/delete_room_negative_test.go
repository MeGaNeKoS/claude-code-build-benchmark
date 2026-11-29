package rooms

import (
	"net/http"
	"testing"

	"roombooking/tests/testapp"
)

const (
	roomHasFutureBookingsCode = "room_has_future_bookings"
	deleteFutureSlot          = "2026-01-02T10:00:00Z"
)

func TestDeleteRoomRefusesAFutureConfirmedBooking(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	baseURL := program.Server.URL
	admin := testapp.AdminToken(t, baseURL)
	member := testapp.MemberToken(t, baseURL, "member@example.com")
	id := decodeRoom(t, createRoom(t, baseURL, admin, roomBody(t, "Board room", 8, nil))).ID
	bookedSlot(t, baseURL, member, id, deleteFutureSlot)

	got := deleteRoom(t, baseURL, admin, roomIDText(id))

	requireProblem(t, got, http.StatusConflict, roomHasFutureBookingsCode)
	if got := getRoom(t, baseURL, admin, roomIDText(id)); got.status != http.StatusOK {
		t.Errorf("room after refused delete: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}
}

func TestDeleteRoomRefusesCallersAndUnknownRooms(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	baseURL := program.Server.URL
	admin := testapp.AdminToken(t, baseURL)
	member := testapp.MemberToken(t, baseURL, "member@example.com")
	live := decodeRoom(t, createRoom(t, baseURL, admin, roomBody(t, "Live room", 8, nil))).ID
	gone := decodeRoom(t, createRoom(t, baseURL, admin, roomBody(t, "Gone room", 8, nil))).ID
	if got := deleteRoom(t, baseURL, admin, roomIDText(gone)); got.status != http.StatusNoContent {
		t.Fatalf("delete room before the table: status = %d, want %d; body %s", got.status, http.StatusNoContent, got.body)
	}
	cases := []struct {
		name       string
		token      string
		id         string
		wantStatus int
		wantCode   string
	}{
		{"member", member, roomIDText(live), http.StatusForbidden, adminOnlyCode},
		{"no token", "", roomIDText(live), unauthorizedStatus, authorizationRequiredCode},
		{"id that does not exist", admin, "999", http.StatusNotFound, roomNotFoundCode},
		{"id that is not a number", admin, "abc", http.StatusNotFound, roomNotFoundCode},
		{"already deleted room", admin, roomIDText(gone), http.StatusNotFound, roomNotFoundCode},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			requireProblem(t, deleteRoom(t, baseURL, tc.token, tc.id), tc.wantStatus, tc.wantCode)
		})
	}
}
