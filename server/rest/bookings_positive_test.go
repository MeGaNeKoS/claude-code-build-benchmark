package rest

import (
	"net/http"
	"testing"
)

func TestCreateBookingAnswers201WithEveryField(t *testing.T) {
	rig := newRoomsRig(t)
	roomID := createdRoomID(t, rig, rig.adminToken(t), "Meeting", 2, roomHoursMonday)

	recorder := postBooking(rig, rig.memberToken(t), bookingBody(roomID, slotStartMonday1000))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201, body %s", recorder.Code, recorder.Body.String())
	}
	body := decodeObject(t, recorder.Body)
	want := map[string]any{
		"room_id":      roomID,
		"start":        slotStartMonday1000,
		"end":          "2026-11-30T11:00:00+02:00",
		"state":        "confirmed",
		"created_at":   "2026-11-29T14:00:00+02:00",
		"cancelled_at": nil,
	}
	for field, value := range want {
		if body[field] != value {
			t.Fatalf("%s = %v, want %v", field, body[field], value)
		}
	}
	if id, _ := body["id"].(string); id == "" {
		t.Fatalf("id = %v, want a non-empty string", body["id"])
	}
	if len(body) != 7 {
		t.Fatalf("booking has %d members, want the seven listed", len(body))
	}
}

func TestCreateBookingReadsUTCStartAsTheConfiguredZone(t *testing.T) {
	rig := newRoomsRig(t)
	roomID := createdRoomID(t, rig, rig.adminToken(t), "Meeting", 2, roomHoursMonday)
	mustBook(t, rig, rig.memberToken(t), roomID, slotStartMonday1000)

	body := mustBook(t, rig, memberWithEmail(t, rig, secondMemberEmail), roomID, "2026-11-30T08:00:00Z")
	if body["start"] != slotStartMonday1000 {
		t.Fatalf("start = %v, want %s in the configured zone", body["start"], slotStartMonday1000)
	}
}

func TestCreateBookingAcceptsSlotThirtyDaysAhead(t *testing.T) {
	rig := newRoomsRig(t)
	roomID := createdRoomID(t, rig, rig.adminToken(t), "Meeting", 2, roomHoursEveryDay)

	recorder := postBooking(rig, rig.memberToken(t), bookingBody(roomID, "2026-12-29T10:00:00+02:00"))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201, body %s", recorder.Code, recorder.Body.String())
	}
}
