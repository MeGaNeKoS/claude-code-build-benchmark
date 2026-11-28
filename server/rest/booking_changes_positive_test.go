package rest

import (
	"net/http"
	"testing"
	"time"
)

func TestCancelBookingAnswers200AndListsItCancelled(t *testing.T) {
	fixture := newChangeFixture(t)
	fixture.now = time.Date(2026, 11, 29, 15, 0, 0, 0, roomZone)

	recorder := cancelRecorder(fixture.rig.handler, fixture.member, fixture.bookingID)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body %s", recorder.Code, recorder.Body.String())
	}
	body := decodeObject(t, recorder.Body)
	want := map[string]any{
		"id":           fixture.bookingID,
		"room_id":      fixture.roomA,
		"start":        changeStart,
		"end":          changeLater,
		"state":        stateCancelled,
		"created_at":   changeBookingCreated,
		"cancelled_at": "2026-11-29T15:00:00+02:00",
	}
	for field, value := range want {
		if body[field] != value {
			t.Fatalf("%s = %v, want %v", field, body[field], value)
		}
	}
	if len(body) != 7 {
		t.Fatalf("booking has %d members, want the seven listed", len(body))
	}
	listed := fixture.listedBooking(t)
	if listed["state"] != stateCancelled || listed["cancelled_at"] != "2026-11-29T15:00:00+02:00" {
		t.Fatalf("listing = %v, want state cancelled at 15:00", listed)
	}
}

func TestCancelledSeatIsFreeForAnotherMember(t *testing.T) {
	rig := newRoomsRig(t)
	roomID := createdRoomID(t, rig, rig.adminToken(t), "Meeting", 1, roomHoursMonday)
	member := rig.memberToken(t)
	bookingID := mustBook(t, rig, member, roomID, slotStartMonday1000)["id"].(string)

	if recorder := cancelRecorder(rig.handler, member, bookingID); recorder.Code != http.StatusOK {
		t.Fatalf("cancel status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	recorder := postBooking(rig, memberWithEmail(t, rig, secondMemberEmail), bookingBody(roomID, slotStartMonday1000))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("rebook status = %d, want 201, body %s", recorder.Code, recorder.Body.String())
	}
}

func TestRescheduleBookingAnswers200AndKeepsTheBookingID(t *testing.T) {
	fixture := newChangeFixture(t)

	sameRoomLater := rescheduleRecorder(fixture.rig.handler, fixture.member, fixture.bookingID, bookingBody(fixture.roomA, changeLater))
	if sameRoomLater.Code != http.StatusOK {
		t.Fatalf("move within room status = %d, want 200, body %s", sameRoomLater.Code, sameRoomLater.Body.String())
	}
	body := decodeObject(t, sameRoomLater.Body)
	if body["id"] != fixture.bookingID || body["room_id"] != fixture.roomA || body["start"] != changeLater || body["created_at"] != changeBookingCreated || body["state"] != stateConfirmed {
		t.Fatalf("moved booking = %v, want the same ID in room A at %s", body, changeLater)
	}

	otherRoom := rescheduleRecorder(fixture.rig.handler, fixture.member, fixture.bookingID, bookingBody(fixture.roomB, changeLater))
	if otherRoom.Code != http.StatusOK {
		t.Fatalf("move to other room status = %d, want 200, body %s", otherRoom.Code, otherRoom.Body.String())
	}
	body = decodeObject(t, otherRoom.Body)
	if body["id"] != fixture.bookingID || body["room_id"] != fixture.roomB || body["start"] != changeLater {
		t.Fatalf("moved booking = %v, want the same ID in room B at %s", body, changeLater)
	}
	assertListedBooking(t, fixture, expectedBooking{roomID: fixture.roomB, start: changeLater, state: stateConfirmed})
}
