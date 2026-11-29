package rooms

import (
	"net/http"
	"reflect"
	"testing"
	"time"

	"roombooking/tests/testapp"
)

const (
	editedRoomName       = "Quiet room"
	ownNameInAnotherCase = "board ROOM"
	startedSlot          = "2026-01-01T10:00:00Z"
	cancelledSlot        = "2026-01-02T15:00:00Z"
	clockAfterStarted    = 11
)

func TestAdminEditsARoomsNameCapacityAndHours(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	baseURL := program.Server.URL
	admin := testapp.AdminToken(t, baseURL)
	created := decodeRoom(t, createRoom(t, baseURL, admin, roomBody(t, "Board room", 8, nil)))

	got := putRoom(t, baseURL, admin, roomIDText(created.ID), roomBody(t, editedRoomName, 12, hoursEveryDay(10, 15)))

	if got.status != http.StatusOK {
		t.Fatalf("edit room: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}
	edited := decodeRoom(t, got)
	if edited.Name != editedRoomName || edited.Capacity != 12 {
		t.Errorf("edited room = %q with capacity %d, want %q with capacity 12", edited.Name, edited.Capacity, editedRoomName)
	}
	if edited.OpeningHours["friday"] == nil || edited.OpeningHours["friday"].Open != 10 || edited.OpeningHours["friday"].Close != 15 {
		t.Errorf("edited friday hours = %+v, want 10 to 15", edited.OpeningHours["friday"])
	}
	read := decodeRoom(t, getRoom(t, baseURL, admin, roomIDText(created.ID)))
	if !reflect.DeepEqual(read, edited) {
		t.Errorf("room read back = %+v, want the edited room %+v", read, edited)
	}
}

func TestEditKeepsTheRoomsOwnNameInAnotherCase(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	baseURL := program.Server.URL
	admin := testapp.AdminToken(t, baseURL)
	created := decodeRoom(t, createRoom(t, baseURL, admin, roomBody(t, "Board room", 8, nil)))

	got := putRoom(t, baseURL, admin, roomIDText(created.ID), roomBody(t, ownNameInAnotherCase, 9, nil))

	if got.status != http.StatusOK {
		t.Fatalf("edit room with its own name: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}
}

func TestEditIgnoresStartedAndCancelledBookings(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	baseURL := program.Server.URL
	admin := testapp.AdminToken(t, baseURL)
	member := testapp.MemberToken(t, baseURL, "member@example.com")
	roomID := decodeRoom(t, createRoom(t, baseURL, admin, roomBody(t, "Board room", 4, nil))).ID
	bookSlot(t, baseURL, member, roomID, startedSlot)
	cancelledBooking := decodeBooking(t, bookSlot(t, baseURL, member, roomID, cancelledSlot))
	if got := cancelBooking(t, baseURL, member, cancelledBooking.ID); got.status != http.StatusOK {
		t.Fatalf("cancel booking: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}
	program.Clock.Set(time.Date(2026, time.January, 1, clockAfterStarted, 0, 0, 0, time.UTC))

	got := putRoom(t, baseURL, admin, roomIDText(roomID), roomBody(t, "Board room", 4, hoursEveryDay(11, 14)))

	if got.status != http.StatusOK {
		t.Fatalf("edit room past a started and a cancelled booking: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}
}
