package rest

import (
	"net/http"
	"testing"
)

func TestMyBookingsListsOnlyTheCallersBookingsInStartOrder(t *testing.T) {
	rig := newRoomsRig(t)
	roomID := createdRoomID(t, rig, rig.adminToken(t), "Meeting", 4, roomHoursEveryDay)
	member := rig.memberToken(t)
	later := mustBook(t, rig, member, roomID, "2026-12-02T10:00:00+02:00")
	earlier := mustBook(t, rig, member, roomID, slotStartMonday1000)
	mustBook(t, rig, memberWithEmail(t, rig, secondMemberEmail), roomID, "2026-11-30T11:00:00+02:00")

	listed := listedBookings(t, rig, member)
	if len(listed) != 2 {
		t.Fatalf("bookings = %v, want the caller's two", listed)
	}
	if listed[0]["id"] != earlier["id"] || listed[1]["id"] != later["id"] {
		t.Fatalf("bookings not in start order: %v", listed)
	}
	first := listed[0]
	if first["room_name"] != "Meeting" || first["cancelled_at"] != nil || first["state"] != "confirmed" || len(first) != 8 {
		t.Fatalf("listing = %v, want room name Meeting, state confirmed, cancelled_at null, eight members", first)
	}
}

func TestMyBookingsFromFiltersByStart(t *testing.T) {
	rig := newRoomsRig(t)
	roomID := createdRoomID(t, rig, rig.adminToken(t), "Meeting", 4, roomHoursEveryDay)
	member := rig.memberToken(t)
	mustBook(t, rig, member, roomID, slotStartMonday1000)
	later := mustBook(t, rig, member, roomID, "2026-12-02T10:00:00+02:00")

	recorder := myBookingsRecorder(rig, member, "from=2026-12-01")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	listed := decodeObject(t, recorder.Body)["bookings"].([]any)
	if len(listed) != 1 || listed[0].(map[string]any)["id"] != later["id"] {
		t.Fatalf("bookings from 2026-12-01 = %v, want only the 12-02 booking", listed)
	}
}
