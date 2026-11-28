package rest

import (
	"net/http"
	"testing"

	"roombooking/services/accounts"
)

func TestJoinWaitlistRefusesWithAProblemCode(t *testing.T) {
	rows := []struct {
		label      string
		prepare    func(t *testing.T, rig roomsRig, admin, member accounts.Token) string
		wantStatus int
		wantCode   string
	}{
		{
			label: "free seat",
			prepare: func(t *testing.T, rig roomsRig, admin, member accounts.Token) string {
				roomID := createdRoomID(t, rig, admin, "Meeting", 2, roomHoursEveryDay)
				mustBook(t, rig, memberWithEmail(t, rig, secondMemberEmail), roomID, slotStartMonday1000)
				return bookingBody(roomID, slotStartMonday1000)
			},
			wantStatus: http.StatusConflict,
			wantCode:   "slot_has_free_seats",
		},
		{
			label: "already booked this hour in another room",
			prepare: func(t *testing.T, rig roomsRig, admin, member accounts.Token) string {
				roomA := createdRoomID(t, rig, admin, "Room A", 4, roomHoursEveryDay)
				roomB := createdRoomID(t, rig, admin, "Room B", 1, roomHoursEveryDay)
				mustBook(t, rig, member, roomA, slotStartMonday1000)
				mustBook(t, rig, memberWithEmail(t, rig, secondMemberEmail), roomB, slotStartMonday1000)
				return bookingBody(roomB, slotStartMonday1000)
			},
			wantStatus: http.StatusConflict,
			wantCode:   "already_booked_this_hour",
		},
		{
			label: "already waiting",
			prepare: func(t *testing.T, rig roomsRig, admin, member accounts.Token) string {
				roomID := createdRoomID(t, rig, admin, "Meeting", 1, roomHoursEveryDay)
				mustBook(t, rig, memberWithEmail(t, rig, secondMemberEmail), roomID, slotStartMonday1000)
				mustJoinWaitlist(t, rig, member, roomID, slotStartMonday1000)
				return bookingBody(roomID, slotStartMonday1000)
			},
			wantStatus: http.StatusConflict,
			wantCode:   "already_waiting",
		},
		{
			label: "unknown room",
			prepare: func(t *testing.T, rig roomsRig, admin, member accounts.Token) string {
				return bookingBody("room-missing", slotStartMonday1000)
			},
			wantStatus: http.StatusNotFound,
			wantCode:   "room_not_found",
		},
		{
			label: "deleted room",
			prepare: func(t *testing.T, rig roomsRig, admin, member accounts.Token) string {
				roomID := createdRoomID(t, rig, admin, "Meeting", 1, roomHoursEveryDay)
				if deleted := deleteRoomRecorder(rig, admin, roomID); deleted.Code != http.StatusNoContent {
					t.Fatalf("delete status = %d, body %s", deleted.Code, deleted.Body.String())
				}
				return bookingBody(roomID, slotStartMonday1000)
			},
			wantStatus: http.StatusNotFound,
			wantCode:   "room_not_found",
		},
		{
			label: "off the hour",
			prepare: func(t *testing.T, rig roomsRig, admin, member accounts.Token) string {
				roomID := createdRoomID(t, rig, admin, "Meeting", 1, roomHoursEveryDay)
				return bookingBody(roomID, "2026-11-30T10:30:00+02:00")
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "slot_not_on_hour",
		},
		{
			label: "closed",
			prepare: func(t *testing.T, rig roomsRig, admin, member accounts.Token) string {
				roomID := createdRoomID(t, rig, admin, "Meeting", 1, roomHoursMonday)
				return bookingBody(roomID, "2026-11-30T20:00:00+02:00")
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "slot_closed",
		},
		{
			label: "started",
			prepare: func(t *testing.T, rig roomsRig, admin, member accounts.Token) string {
				roomID := createdRoomID(t, rig, admin, "Meeting", 1, roomHoursEveryDay)
				return bookingBody(roomID, "2026-11-29T10:00:00+02:00")
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "slot_started",
		},
		{
			label: "too far ahead",
			prepare: func(t *testing.T, rig roomsRig, admin, member accounts.Token) string {
				roomID := createdRoomID(t, rig, admin, "Meeting", 1, roomHoursEveryDay)
				return bookingBody(roomID, "2027-01-15T10:00:00+02:00")
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "slot_too_far_ahead",
		},
		{
			label: "invalid instant",
			prepare: func(t *testing.T, rig roomsRig, admin, member accounts.Token) string {
				roomID := createdRoomID(t, rig, admin, "Meeting", 1, roomHoursEveryDay)
				return bookingBody(roomID, "tomorrow")
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "validation_failed",
		},
		{
			label: "missing room",
			prepare: func(t *testing.T, rig roomsRig, admin, member accounts.Token) string {
				return `{"start":"2026-11-30T10:00:00+02:00"}`
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "validation_failed",
		},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			rig := newRoomsRig(t)
			admin := rig.adminToken(t)
			member := rig.memberToken(t)
			body := row.prepare(t, rig, admin, member)

			recorder := postWaitlist(rig, member, body)

			if recorder.Code != row.wantStatus {
				t.Fatalf("status = %d, want %d, body %s", recorder.Code, row.wantStatus, recorder.Body.String())
			}
			if problem := decodeProblem(t, recorder.Body); problem.Code != row.wantCode {
				t.Fatalf("code = %q, want %q", problem.Code, row.wantCode)
			}
		})
	}
}

func TestJoinWaitlistRefusesAMalformedBody(t *testing.T) {
	rig := newRoomsRig(t)
	member := rig.memberToken(t)

	recorder := postWaitlist(rig, member, `{"room_id":`)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body %s", recorder.Code, http.StatusBadRequest, recorder.Body.String())
	}
}

func TestJoinWaitlistRefusesAnAnonymousCaller(t *testing.T) {
	rig := newRoomsRig(t)
	roomID := createdRoomID(t, rig, rig.adminToken(t), "Meeting", 1, roomHoursEveryDay)

	recorder := postWaitlist(rig, "", bookingBody(roomID, slotStartMonday1000))

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
}

func TestWithdrawEntryRefusesAnotherPersonsEntry(t *testing.T) {
	rig := newRoomsRig(t)
	roomID := createdRoomID(t, rig, rig.adminToken(t), "Meeting", 1, roomHoursEveryDay)
	mustBook(t, rig, memberWithEmail(t, rig, secondMemberEmail), roomID, slotStartMonday1000)
	owner := rig.memberToken(t)
	joined := mustJoinWaitlist(t, rig, owner, roomID, slotStartMonday1000)

	recorder := withdrawWaitlistRecorder(rig, memberWithEmail(t, rig, thirdMemberEmail), joined["id"].(string))

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d, body %s", recorder.Code, http.StatusNotFound, recorder.Body.String())
	}
	if problem := decodeProblem(t, recorder.Body); problem.Code != "entry_not_found" {
		t.Fatalf("code = %q, want entry_not_found", problem.Code)
	}
}

func TestWithdrawEntryRefusesAnUnknownID(t *testing.T) {
	rig := newRoomsRig(t)
	member := rig.memberToken(t)

	recorder := withdrawWaitlistRecorder(rig, member, "entry-missing")

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d, body %s", recorder.Code, http.StatusNotFound, recorder.Body.String())
	}
	if problem := decodeProblem(t, recorder.Body); problem.Code != "entry_not_found" {
		t.Fatalf("code = %q, want entry_not_found", problem.Code)
	}
}

func TestWithdrawEntryTwiceAnswersEntryNotWaiting(t *testing.T) {
	rig := newRoomsRig(t)
	roomID := createdRoomID(t, rig, rig.adminToken(t), "Meeting", 1, roomHoursEveryDay)
	mustBook(t, rig, memberWithEmail(t, rig, secondMemberEmail), roomID, slotStartMonday1000)
	member := rig.memberToken(t)
	joined := mustJoinWaitlist(t, rig, member, roomID, slotStartMonday1000)
	id := joined["id"].(string)
	if first := withdrawWaitlistRecorder(rig, member, id); first.Code != http.StatusOK {
		t.Fatalf("first withdraw status = %d, body %s", first.Code, first.Body.String())
	}

	recorder := withdrawWaitlistRecorder(rig, member, id)

	if recorder.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d, body %s", recorder.Code, http.StatusConflict, recorder.Body.String())
	}
	if problem := decodeProblem(t, recorder.Body); problem.Code != "entry_not_waiting" {
		t.Fatalf("code = %q, want entry_not_waiting", problem.Code)
	}
}

func TestMyWaitlistEntriesRefusesABadFrom(t *testing.T) {
	rig := newRoomsRig(t)
	member := rig.memberToken(t)

	recorder := myWaitlistRecorder(rig, member, "from=not-a-date")

	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d, body %s", recorder.Code, http.StatusUnprocessableEntity, recorder.Body.String())
	}
	problem := decodeProblem(t, recorder.Body)
	if len(problem.Errors) != 1 || problem.Errors[0].Field != "from" || problem.Errors[0].Code != "invalid_date" {
		t.Fatalf("errors = %v, want invalid_date on from", problem.Errors)
	}
}
