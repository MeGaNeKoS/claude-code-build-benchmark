package rest

import (
	"net/http"
	"reflect"
	"testing"
	"time"
)

func closedWeekJSON(open map[string]any) map[string]any {
	week := map[string]any{}
	for _, day := range []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"} {
		week[day] = nil
	}
	for day, hours := range open {
		week[day] = hours
	}
	return week
}

func TestReplaceRoomAnswersReplacedRoomAndReadsItBack(t *testing.T) {
	rig := newRoomsRig(t)
	admin := rig.adminToken(t)
	created := authorizedRequest(rig.handler, http.MethodPost, roomsPath, admin, roomBody("Meeting", 8, roomHoursWeek))
	if created.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body %s", created.Code, created.Body.String())
	}
	before := decodeObject(t, created.Body)
	id := before["id"].(string)

	replaced := authorizedRequest(rig.handler, http.MethodPut, roomsPath+"/"+id, admin, roomBody("Boardroom", 3, `{"tuesday":{"open":9,"close":17}}`))

	if replaced.Code != http.StatusOK {
		t.Fatalf("replace status = %d, body %s", replaced.Code, replaced.Body.String())
	}
	want := map[string]any{
		"id":         id,
		"name":       "Boardroom",
		"capacity":   3.0,
		"created_at": before["created_at"],
		"opening_hours": closedWeekJSON(map[string]any{
			"tuesday": map[string]any{"open": 9.0, "close": 17.0},
		}),
	}
	if got := decodeObject(t, replaced.Body); !reflect.DeepEqual(got, want) {
		t.Fatalf("replace body = %v, want %v", got, want)
	}
	read := authorizedRequest(rig.handler, http.MethodGet, roomsPath+"/"+id, admin, "")
	if got := decodeObject(t, read.Body); !reflect.DeepEqual(got, want) {
		t.Fatalf("GET body after replace = %v, want %v", got, want)
	}
}

func TestReplaceRoomAcceptsCapacityEqualToBookedCount(t *testing.T) {
	rig := newRoomsRig(t)
	admin := rig.adminToken(t)
	roomID := createdRoomID(t, rig, admin, "Meeting", 4, roomHoursEveryDay)
	mustBook(t, rig, memberWithEmail(t, rig, testEmail), roomID, slotStartMonday1000)
	mustBook(t, rig, memberWithEmail(t, rig, secondMemberEmail), roomID, slotStartMonday1000)

	recorder := authorizedRequest(rig.handler, http.MethodPut, roomsPath+"/"+roomID, admin, roomBody("Meeting", 2, roomHoursEveryDay))

	if recorder.Code != http.StatusOK {
		t.Fatalf("replace status = %d, body %s", recorder.Code, recorder.Body.String())
	}
}

func TestDeleteRoomAnswersNoContentAndRoomLeavesListings(t *testing.T) {
	rig := newRoomsRig(t)
	admin := rig.adminToken(t)
	roomID := createdRoomID(t, rig, admin, "Meeting", 8, roomHoursWeek)

	recorder := authorizedRequest(rig.handler, http.MethodDelete, roomsPath+"/"+roomID, admin, "")

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	if recorder.Body.Len() != 0 {
		t.Fatalf("delete body = %q, want none", recorder.Body.String())
	}
	if listed := listedRooms(t, rig.handler, admin); len(listed) != 0 {
		t.Fatalf("listed rooms = %v, want none", listed)
	}
	if read := authorizedRequest(rig.handler, http.MethodGet, roomsPath+"/"+roomID, admin, ""); read.Code != http.StatusNotFound {
		t.Fatalf("GET deleted room status = %d, want 404", read.Code)
	}
	if reused := authorizedRequest(rig.handler, http.MethodPost, roomsPath, admin, roomBody("Meeting", 8, roomHoursWeek)); reused.Code != http.StatusCreated {
		t.Fatalf("reuse name status = %d, body %s", reused.Code, reused.Body.String())
	}
}

func TestDeleteRoomKeepsStartedBookingsInMemberHistory(t *testing.T) {
	now := testStart
	rig := newRoomsRigAt(t, roomZone, func() time.Time { return now })
	admin := rig.adminToken(t)
	member := memberWithEmail(t, rig, testEmail)
	roomID := createdRoomID(t, rig, admin, "Meeting", 8, roomHoursEveryDay)
	mustBook(t, rig, member, roomID, slotStartMonday1000)
	now = time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)

	deleted := authorizedRequest(rig.handler, http.MethodDelete, roomsPath+"/"+roomID, admin, "")

	if deleted.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, body %s", deleted.Code, deleted.Body.String())
	}
	history := myBookingsRecorder(rig, member, "from=2026-11-30&to=2026-11-30")
	if history.Code != http.StatusOK {
		t.Fatalf("my bookings status = %d, body %s", history.Code, history.Body.String())
	}
	entries := decodeObject(t, history.Body)["bookings"].([]any)
	if len(entries) != 1 || entries[0].(map[string]any)["room_name"] != "Meeting" {
		t.Fatalf("my bookings = %v, want the one booking with room name Meeting", entries)
	}
}
