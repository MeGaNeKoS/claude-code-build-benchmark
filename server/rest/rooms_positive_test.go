package rest

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestAdminCreatesRoomAnswers201WithEveryField(t *testing.T) {
	rig := newRoomsRig(t)
	token := rig.adminToken(t)

	recorder := authorizedRequest(rig.handler, http.MethodPost, roomsPath, token, roomBody("Meeting", 8, roomHoursWeek))

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	var room map[string]any
	if err := json.NewDecoder(recorder.Body).Decode(&room); err != nil {
		t.Fatalf("decode room body: %v", err)
	}
	if room["id"] != "room-1" || room["name"] != "Meeting" || room["capacity"] != float64(8) {
		t.Fatalf("room fields = %v, want id room-1, name Meeting, capacity 8", room)
	}
	if room["created_at"] != "2026-11-29T14:00:00+02:00" {
		t.Fatalf("created_at = %v, want RFC 3339 in the configured zone", room["created_at"])
	}
	hours, ok := room["opening_hours"].(map[string]any)
	if !ok || len(hours) != 7 {
		t.Fatalf("opening_hours = %v, want seven weekday keys", room["opening_hours"])
	}
	wantDays := map[string]any{
		"monday":   map[string]any{"open": float64(8), "close": float64(18)},
		"tuesday":  nil,
		"saturday": map[string]any{"open": float64(0), "close": float64(24)},
		"sunday":   nil,
	}
	for day, want := range wantDays {
		if got := hours[day]; !jsonEqual(t, got, want) {
			t.Fatalf("opening_hours.%s = %v, want %v", day, got, want)
		}
	}
}

func TestSignedInCallersListAndReadRoomsInStoreOrder(t *testing.T) {
	rig := newRoomsRig(t)
	admin := rig.adminToken(t)
	mustCreateRoom(t, rig.handler, admin, "Zebra")
	mustCreateRoom(t, rig.handler, admin, "apple")
	member := rig.memberToken(t)

	rooms := listedRooms(t, rig.handler, member)
	if len(rooms) != 2 || rooms[0]["name"] != "apple" || rooms[1]["name"] != "Zebra" {
		t.Fatalf("listed rooms = %v, want apple then Zebra", rooms)
	}
	recorder := authorizedRequest(rig.handler, http.MethodGet, roomsPath+"/room-1", member, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("read room status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	var room map[string]any
	if err := json.NewDecoder(recorder.Body).Decode(&room); err != nil {
		t.Fatalf("decode room body: %v", err)
	}
	if room["name"] != "Zebra" {
		t.Fatalf("read room name = %v, want Zebra", room["name"])
	}
}

func jsonEqual(t *testing.T, got, want any) bool {
	t.Helper()
	gotText, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal got: %v", err)
	}
	wantText, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal want: %v", err)
	}
	return string(gotText) == string(wantText)
}
