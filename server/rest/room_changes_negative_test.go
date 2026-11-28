package rest

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	"roombooking/services/accounts"
)

func TestRoomChangesRefuseCallersAndNames(t *testing.T) {
	rig := newRoomsRig(t)
	admin := rig.adminToken(t)
	member := rig.memberToken(t)
	roomID := createdRoomID(t, rig, admin, "Meeting", 8, roomHoursWeek)
	createdRoomID(t, rig, admin, "Lab", 8, roomHoursWeek)
	replaceBody := roomBody("Meeting", 8, roomHoursWeek)
	rows := []struct {
		label  string
		method string
		id     string
		token  accounts.Token
		body   string
		status int
		code   string
	}{
		{"member replaces", http.MethodPut, roomID, member, replaceBody, http.StatusForbidden, "permission_required"},
		{"member deletes", http.MethodDelete, roomID, member, "", http.StatusForbidden, "permission_required"},
		{"no token replaces", http.MethodPut, roomID, "", replaceBody, http.StatusUnauthorized, "authorization_required"},
		{"no token deletes", http.MethodDelete, roomID, "", "", http.StatusUnauthorized, "authorization_required"},
		{"unknown room replaces", http.MethodPut, "room-missing", admin, replaceBody, http.StatusNotFound, "room_not_found"},
		{"unknown room deletes", http.MethodDelete, "room-missing", admin, "", http.StatusNotFound, "room_not_found"},
		{"name held by another room", http.MethodPut, roomID, admin, roomBody("Lab", 8, roomHoursWeek), http.StatusConflict, "room_name_taken"},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			recorder := authorizedRequest(rig.handler, row.method, roomsPath+"/"+row.id, row.token, row.body)

			if recorder.Code != row.status {
				t.Fatalf("status = %d, want %d, body %s", recorder.Code, row.status, recorder.Body.String())
			}
			if problem := decodeProblem(t, recorder.Body); problem.Code != row.code {
				t.Fatalf("code = %q, want %q", problem.Code, row.code)
			}
		})
	}
}

func TestRoomChangesOnDeletedRoomAnswerNotFound(t *testing.T) {
	rig := newRoomsRig(t)
	admin := rig.adminToken(t)
	roomID := createdRoomID(t, rig, admin, "Meeting", 8, roomHoursWeek)
	if deleted := authorizedRequest(rig.handler, http.MethodDelete, roomsPath+"/"+roomID, admin, ""); deleted.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, body %s", deleted.Code, deleted.Body.String())
	}

	replaced := authorizedRequest(rig.handler, http.MethodPut, roomsPath+"/"+roomID, admin, roomBody("Meeting", 8, roomHoursWeek))
	deletedAgain := authorizedRequest(rig.handler, http.MethodDelete, roomsPath+"/"+roomID, admin, "")

	if replaced.Code != http.StatusNotFound {
		t.Fatalf("replace deleted room status = %d, want 404", replaced.Code)
	}
	if deletedAgain.Code != http.StatusNotFound {
		t.Fatalf("delete deleted room status = %d, want 404", deletedAgain.Code)
	}
}

func TestReplaceRoomRefusesCapacityOutOfRange(t *testing.T) {
	rig := newRoomsRig(t)
	admin := rig.adminToken(t)
	roomID := createdRoomID(t, rig, admin, "Meeting", 8, roomHoursWeek)

	recorder := authorizedRequest(rig.handler, http.MethodPut, roomsPath+"/"+roomID, admin, roomBody("Meeting", 0, roomHoursWeek))

	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	problem := decodeProblem(t, recorder.Body)
	if problem.Code != "validation_failed" || len(problem.Errors) != 1 || problem.Errors[0].Field != "capacity" {
		t.Fatalf("problem = %+v, want validation_failed on capacity", problem)
	}
}

func TestReplaceRoomStrandingBookingsAnswersConflictAndKeepsRoom(t *testing.T) {
	rig := newRoomsRig(t)
	admin := rig.adminToken(t)
	member := memberWithEmail(t, rig, testEmail)
	roomID := createdRoomID(t, rig, admin, "Meeting", 2, roomHoursEveryDay)
	mustBook(t, rig, member, roomID, "2026-11-30T10:00:00+02:00")
	mustBook(t, rig, member, roomID, "2026-11-30T11:00:00+02:00")
	before := decodeObject(t, authorizedRequest(rig.handler, http.MethodGet, roomsPath+"/"+roomID, admin, "").Body)

	recorder := authorizedRequest(rig.handler, http.MethodPut, roomsPath+"/"+roomID, admin, roomBody("Meeting", 2, roomHoursNone))

	if recorder.Code != http.StatusConflict {
		t.Fatalf("status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	body := decodeObject(t, recorder.Body)
	wantSlots := []any{"2026-11-30T10:00:00+02:00", "2026-11-30T11:00:00+02:00"}
	if body["code"] != "edit_strands_bookings" || !reflect.DeepEqual(body["stranded_slots"], wantSlots) || body["stranded_total"] != 2.0 {
		t.Fatalf("problem = %v, want edit_strands_bookings with two slots in order", body)
	}
	after := decodeObject(t, authorizedRequest(rig.handler, http.MethodGet, roomsPath+"/"+roomID, admin, "").Body)
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("room after refused edit = %v, want %v", after, before)
	}
}

func TestReplaceRoomBelowBookedCountAnswersConflict(t *testing.T) {
	rig := newRoomsRig(t)
	admin := rig.adminToken(t)
	roomID := createdRoomID(t, rig, admin, "Meeting", 4, roomHoursEveryDay)
	mustBook(t, rig, memberWithEmail(t, rig, testEmail), roomID, slotStartMonday1000)
	mustBook(t, rig, memberWithEmail(t, rig, secondMemberEmail), roomID, slotStartMonday1000)

	recorder := authorizedRequest(rig.handler, http.MethodPut, roomsPath+"/"+roomID, admin, roomBody("Meeting", 1, roomHoursEveryDay))

	if recorder.Code != http.StatusConflict {
		t.Fatalf("status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	body := decodeObject(t, recorder.Body)
	if body["code"] != "edit_strands_bookings" || body["stranded_total"] != 1.0 {
		t.Fatalf("problem = %v, want edit_strands_bookings with total 1", body)
	}
}

func TestDeleteRoomWithFutureBookingAnswersConflictAndKeepsRoom(t *testing.T) {
	rig := newRoomsRig(t)
	admin := rig.adminToken(t)
	roomID := createdRoomID(t, rig, admin, "Meeting", 8, roomHoursEveryDay)
	mustBook(t, rig, memberWithEmail(t, rig, testEmail), roomID, slotStartMonday1000)

	recorder := authorizedRequest(rig.handler, http.MethodDelete, roomsPath+"/"+roomID, admin, "")

	if recorder.Code != http.StatusConflict {
		t.Fatalf("status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	if problem := decodeProblem(t, recorder.Body); problem.Code != "room_has_future_bookings" {
		t.Fatalf("code = %q, want room_has_future_bookings", problem.Code)
	}
	if read := authorizedRequest(rig.handler, http.MethodGet, roomsPath+"/"+roomID, admin, ""); read.Code != http.StatusOK {
		t.Fatalf("GET room after refused delete status = %d, want 200", read.Code)
	}
}

func TestRoomChangeProblemsOmitStrandingMembersUnlessStranded(t *testing.T) {
	rig := newRoomsRig(t)
	member := rig.memberToken(t)

	recorder := authorizedRequest(rig.handler, http.MethodGet, roomsPath+"/room-missing", member, "")

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	raw := recorder.Body.String()
	if strings.Contains(raw, "stranded_slots") || strings.Contains(raw, "stranded_total") {
		t.Fatalf("404 problem body carries stranding members: %s", raw)
	}
}
