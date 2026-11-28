package rest

import (
	"net/http"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"
)

func TestDayViewShowsSeatsWithoutBookingsForMember(t *testing.T) {
	rig := newRoomsRig(t)
	roomID := createdRoomID(t, rig, rig.adminToken(t), "Meeting", 2, roomHoursMonday)
	member := rig.memberToken(t)
	mustBook(t, rig, member, roomID, slotStartMonday1000)
	mustBook(t, rig, memberWithEmail(t, rig, secondMemberEmail), roomID, slotStartMonday1000)

	recorder := dayViewRecorder(rig, member, roomID, "date=2026-11-30")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	if strings.Contains(recorder.Body.String(), `"bookings"`) {
		t.Fatalf("member's day view carries a bookings member: %s", recorder.Body.String())
	}
	body := decodeObject(t, recorder.Body)
	if body["room_id"] != roomID || body["date"] != "2026-11-30" {
		t.Fatalf("room_id and date = %v and %v, want %s and 2026-11-30", body["room_id"], body["date"], roomID)
	}
	slots := body["slots"].([]any)
	if len(slots) != 10 {
		t.Fatalf("slots = %d, want 10 for Monday 8 to 18", len(slots))
	}
	slot := slotByStart(t, slots, slotStartMonday1000)
	if slot["taken"] != float64(2) || slot["capacity"] != float64(2) || slot["end"] != "2026-11-30T11:00:00+02:00" {
		t.Fatalf("10:00 slot = %v, want taken 2 of 2 ending 11:00", slot)
	}
}

func TestDayViewListsBookingsForAdmin(t *testing.T) {
	rig := newRoomsRig(t)
	admin := rig.adminToken(t)
	roomID := createdRoomID(t, rig, admin, "Meeting", 2, roomHoursMonday)
	first := mustBook(t, rig, rig.memberToken(t), roomID, slotStartMonday1000)
	second := mustBook(t, rig, memberWithEmail(t, rig, secondMemberEmail), roomID, slotStartMonday1000)

	recorder := dayViewRecorder(rig, admin, roomID, "date=2026-11-30")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	slots := decodeObject(t, recorder.Body)["slots"].([]any)
	listed := slotByStart(t, slots, slotStartMonday1000)["bookings"].([]any)
	if len(listed) != 2 {
		t.Fatalf("10:00 bookings = %v, want both bookings", listed)
	}
	wantEmails := map[string]string{first["id"].(string): testEmail, second["id"].(string): secondMemberEmail}
	for _, entry := range listed {
		fields := entry.(map[string]any)
		if wantEmails[fields["id"].(string)] != fields["email"] {
			t.Fatalf("booking entry %v does not match a booking made here", fields)
		}
	}
	empty, ok := slotByStart(t, slots, "2026-11-30T09:00:00+02:00")["bookings"].([]any)
	if !ok || len(empty) != 0 {
		t.Fatalf("09:00 bookings = %v, want an empty list", empty)
	}
}

func TestDayViewCountsLocalHoursOnDaylightSavingDays(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatalf("LoadLocation: %v", err)
	}
	rig := newRoomsRigInZone(t, berlin)
	admin := rig.adminToken(t)
	roomID := createdRoomID(t, rig, admin, "Meeting", 2, roomHoursEveryDay)

	springBody := decodeObject(t, dayViewRecorder(rig, admin, roomID, "date=2026-03-29").Body)
	if got := len(springBody["slots"].([]any)); got != 23 {
		t.Fatalf("spring forward day slots = %d, want 23", got)
	}
	autumn := dayViewRecorder(rig, admin, roomID, "date=2026-10-25")
	autumnSlots := decodeObject(t, autumn.Body)["slots"].([]any)
	if got := len(autumnSlots); got != 25 {
		t.Fatalf("fall back day slots = %d, want 25", got)
	}
	for _, start := range []string{"2026-10-25T02:00:00+02:00", "2026-10-25T02:00:00+01:00"} {
		slotByStart(t, autumnSlots, start)
	}
}

func slotByStart(t *testing.T, slots []any, start string) map[string]any {
	t.Helper()
	for _, entry := range slots {
		slot := entry.(map[string]any)
		if slot["start"] == start {
			return slot
		}
	}
	t.Fatalf("no slot starts at %s in %v", start, slots)
	return nil
}
