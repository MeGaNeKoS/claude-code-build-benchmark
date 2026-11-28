package rest

import (
	"net/http"
	"testing"
)

func TestCancelPromotesTheWaiterIntoTheSeatOverHTTP(t *testing.T) {
	rig := newRoomsRig(t)
	roomID := createdRoomID(t, rig, rig.adminToken(t), "Meeting", 1, roomHoursEveryDay)
	holder := rig.memberToken(t)
	booked := mustBook(t, rig, holder, roomID, slotStartMonday1000)
	waiter := memberWithEmail(t, rig, secondMemberEmail)
	joined := mustJoinWaitlist(t, rig, waiter, roomID, slotStartMonday1000)

	if recorder := cancelRecorder(rig.handler, holder, booked["id"].(string)); recorder.Code != http.StatusOK {
		t.Fatalf("cancel status = %d, body %s", recorder.Code, recorder.Body.String())
	}

	bookings := listedBookings(t, rig, waiter)
	if len(bookings) != 1 || bookings[0]["room_id"] != roomID || bookings[0]["start"] != slotStartMonday1000 || bookings[0]["state"] != "confirmed" {
		t.Fatalf("waiter bookings = %v, want one confirmed booking of the slot", bookings)
	}
	entry := listedEntryByID(t, listedWaitlistEntries(t, rig, waiter, waitlistQuery), joined["id"])
	if entry["state"] != "promoted" {
		t.Fatalf("waitlist entry = %v, want state promoted", entry)
	}
}
