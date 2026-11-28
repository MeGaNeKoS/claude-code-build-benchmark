package rest

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestJoinWaitlistAnswersTheWaitingEntry(t *testing.T) {
	rig := newRoomsRig(t)
	roomID := createdRoomID(t, rig, rig.adminToken(t), "Meeting", 1, roomHoursEveryDay)
	mustBook(t, rig, memberWithEmail(t, rig, secondMemberEmail), roomID, slotStartMonday1000)
	member := rig.memberToken(t)

	recorder := postWaitlist(rig, member, bookingBody(roomID, slotStartMonday1000))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	joined := decodeObject(t, recorder.Body)
	want := map[string]any{
		"room_id":   roomID,
		"start":     slotStartMonday1000,
		"end":       "2026-11-30T11:00:00+02:00",
		"state":     "waiting",
		"joined_at": joinedAtTestStart,
		"ended_at":  nil,
	}
	for field, value := range want {
		if joined[field] != value {
			t.Fatalf("%s = %v, want %v in %v", field, joined[field], value, joined)
		}
	}
	if id, _ := joined["id"].(string); id == "" {
		t.Fatalf("id = %v, want a non-empty string", joined["id"])
	}
	if len(joined) != 7 {
		t.Fatalf("entry has %d members, want seven: %v", len(joined), joined)
	}
}

func TestWithdrawEntryEndsTheWaitingEntry(t *testing.T) {
	rig := newRoomsRig(t)
	roomID := createdRoomID(t, rig, rig.adminToken(t), "Meeting", 1, roomHoursEveryDay)
	mustBook(t, rig, memberWithEmail(t, rig, secondMemberEmail), roomID, slotStartMonday1000)
	member := rig.memberToken(t)
	joined := mustJoinWaitlist(t, rig, member, roomID, slotStartMonday1000)

	recorder := withdrawWaitlistRecorder(rig, member, joined["id"].(string))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	withdrawn := decodeObject(t, recorder.Body)
	if withdrawn["state"] != "withdrawn" || withdrawn["ended_at"] != joinedAtTestStart {
		t.Fatalf("withdrawn entry = %v, want state withdrawn and ended_at %s", withdrawn, joinedAtTestStart)
	}
}

func TestMyWaitlistEntriesListsOnlyTheCallersEntriesWithRoomNames(t *testing.T) {
	rig := newRoomsRig(t)
	roomID := createdRoomID(t, rig, rig.adminToken(t), "Meeting", 1, roomHoursEveryDay)
	filler := memberWithEmail(t, rig, secondMemberEmail)
	mustBook(t, rig, filler, roomID, slotStartMonday1000)
	mustBook(t, rig, filler, roomID, slotStartMonday1100)
	first := rig.memberToken(t)
	other := memberWithEmail(t, rig, thirdMemberEmail)
	mine := mustJoinWaitlist(t, rig, first, roomID, slotStartMonday1000)
	mustJoinWaitlist(t, rig, other, roomID, slotStartMonday1100)

	recorder := myWaitlistRecorder(rig, first, waitlistQuery)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	if strings.Contains(recorder.Body.String(), `"position"`) {
		t.Fatalf("listing carries a position member: %s", recorder.Body.String())
	}
	listed := listedWaitlistEntries(t, rig, first, waitlistQuery)
	if len(listed) != 1 {
		t.Fatalf("entries = %v, want the caller's one", listed)
	}
	entry := listedEntryByID(t, listed, mine["id"])
	if entry["room_name"] != "Meeting" || entry["state"] != "waiting" || len(entry) != 8 {
		t.Fatalf("listing = %v, want room name Meeting, state waiting, eight members", entry)
	}
}

func TestMyWaitlistEntriesOrdersEntriesByStart(t *testing.T) {
	rig := newRoomsRig(t)
	roomID := createdRoomID(t, rig, rig.adminToken(t), "Meeting", 1, roomHoursEveryDay)
	filler := memberWithEmail(t, rig, secondMemberEmail)
	mustBook(t, rig, filler, roomID, slotStartMonday1000)
	mustBook(t, rig, filler, roomID, slotStartMonday1100)
	member := rig.memberToken(t)
	later := mustJoinWaitlist(t, rig, member, roomID, slotStartMonday1100)
	earlier := mustJoinWaitlist(t, rig, member, roomID, slotStartMonday1000)

	listed := listedWaitlistEntries(t, rig, member, waitlistQuery)
	if len(listed) != 2 || listed[0]["id"] != earlier["id"] || listed[1]["id"] != later["id"] {
		t.Fatalf("entries not in start order: %v", listed)
	}
}

func TestBookingASlotDropsTheWaitingEntryForThatHourInAnotherRoom(t *testing.T) {
	rig := newRoomsRig(t)
	admin := rig.adminToken(t)
	roomB := createdRoomID(t, rig, admin, "Room B", 1, roomHoursEveryDay)
	roomA := createdRoomID(t, rig, admin, "Room A", 1, roomHoursEveryDay)
	mustBook(t, rig, memberWithEmail(t, rig, secondMemberEmail), roomB, slotStartMonday1000)
	member := rig.memberToken(t)
	waiting := mustJoinWaitlist(t, rig, member, roomB, slotStartMonday1000)
	mustBook(t, rig, member, roomA, slotStartMonday1000)

	listed := listedWaitlistEntries(t, rig, member, waitlistQuery)
	entry := listedEntryByID(t, listed, waiting["id"])
	if entry["state"] != "dropped" || entry["ended_at"] != joinedAtTestStart {
		t.Fatalf("waiting entry = %v, want state dropped at the clock", entry)
	}
}

func TestDeletingARoomDropsItsWaitingEntries(t *testing.T) {
	clock := testStart
	rig := newRoomsRigAt(t, roomZone, func() time.Time { return clock })
	admin := rig.adminToken(t)
	roomID := createdRoomID(t, rig, admin, "Meeting", 1, roomHoursEveryDay)
	mustBook(t, rig, memberWithEmail(t, rig, secondMemberEmail), roomID, slotStartMonday1000)
	member := rig.memberToken(t)
	waiting := mustJoinWaitlist(t, rig, member, roomID, slotStartMonday1000)

	clock = time.Date(2026, 11, 30, 8, 30, 0, 0, time.UTC)
	if deleted := deleteRoomRecorder(rig, admin, roomID); deleted.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, body %s", deleted.Code, deleted.Body.String())
	}

	listed := listedWaitlistEntries(t, rig, member, waitlistQuery)
	entry := listedEntryByID(t, listed, waiting["id"])
	if entry["state"] != "dropped" {
		t.Fatalf("waiting entry = %v, want state dropped", entry)
	}
}
