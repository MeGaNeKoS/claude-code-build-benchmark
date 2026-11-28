package rest

import (
	"net/http"
	"strings"
	"testing"
)

func TestCreateBookingRefusesRulesWithStatusAndCode(t *testing.T) {
	rows := []struct {
		label      string
		hours      string
		roomID     string
		start      string
		wantStatus int
		wantCode   string
	}{
		{label: "unknown room", hours: roomHoursEveryDay, roomID: "no-such-room", start: slotStartMonday1000, wantStatus: http.StatusNotFound, wantCode: "room_not_found"},
		{label: "start off the hour", hours: roomHoursEveryDay, start: "2026-11-30T10:30:00+02:00", wantStatus: http.StatusUnprocessableEntity, wantCode: "slot_not_on_hour"},
		{label: "closed hour", hours: roomHoursMonday, start: "2026-11-30T19:00:00+02:00", wantStatus: http.StatusUnprocessableEntity, wantCode: "slot_closed"},
		{label: "slot at the clock instant", hours: roomHoursEveryDay, start: "2026-11-29T14:00:00+02:00", wantStatus: http.StatusUnprocessableEntity, wantCode: "slot_started"},
		{label: "slot 31 days ahead", hours: roomHoursEveryDay, start: "2026-12-30T00:00:00+02:00", wantStatus: http.StatusUnprocessableEntity, wantCode: "slot_too_far_ahead"},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			rig := newRoomsRig(t)
			roomID := row.roomID
			if roomID == "" {
				roomID = createdRoomID(t, rig, rig.adminToken(t), "Meeting", 2, row.hours)
			}
			member := rig.memberToken(t)

			recorder := postBooking(rig, member, bookingBody(roomID, row.start))
			if recorder.Code != row.wantStatus {
				t.Fatalf("status = %d, want %d, body %s", recorder.Code, row.wantStatus, recorder.Body.String())
			}
			if problem := decodeProblem(t, recorder.Body); problem.Code != row.wantCode {
				t.Fatalf("code = %q, want %q", problem.Code, row.wantCode)
			}
			if bookings := listedBookings(t, rig, member); len(bookings) != 0 {
				t.Fatalf("refused booking was stored: %v", bookings)
			}
		})
	}
}

func TestCreateBookingRefusesMemberWhoHoldsThisHourElsewhere(t *testing.T) {
	rig := newRoomsRig(t)
	admin := rig.adminToken(t)
	first := createdRoomID(t, rig, admin, "Meeting", 2, roomHoursMonday)
	second := createdRoomID(t, rig, admin, "Lab", 2, roomHoursMonday)
	member := rig.memberToken(t)
	mustBook(t, rig, member, first, slotStartMonday1000)

	recorder := postBooking(rig, member, bookingBody(second, slotStartMonday1000))
	if recorder.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409, body %s", recorder.Code, recorder.Body.String())
	}
	if problem := decodeProblem(t, recorder.Body); problem.Code != "already_booked_this_hour" {
		t.Fatalf("code = %q, want already_booked_this_hour", problem.Code)
	}
}

func TestCreateBookingRefusesSlotWithNoSeatLeft(t *testing.T) {
	rig := newRoomsRig(t)
	roomID := createdRoomID(t, rig, rig.adminToken(t), "Meeting", 1, roomHoursMonday)
	mustBook(t, rig, rig.memberToken(t), roomID, slotStartMonday1000)

	recorder := postBooking(rig, memberWithEmail(t, rig, secondMemberEmail), bookingBody(roomID, slotStartMonday1000))
	if recorder.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409, body %s", recorder.Code, recorder.Body.String())
	}
	if problem := decodeProblem(t, recorder.Body); problem.Code != "slot_full" {
		t.Fatalf("code = %q, want slot_full", problem.Code)
	}
}

func TestCreateBookingRefusesMalformedFieldsBeforeTheService(t *testing.T) {
	rows := []struct {
		label      string
		body       func(roomID string) string
		wantStatus int
		wantCode   string
		wantFields []string
	}{
		{
			label:      "start without an offset",
			body:       func(roomID string) string { return bookingBody(roomID, "2026-11-30T10:00:00") },
			wantStatus: http.StatusUnprocessableEntity, wantCode: "validation_failed",
			wantFields: []string{"start:invalid_instant"},
		},
		{
			label:      "start that is not a date and time",
			body:       func(roomID string) string { return bookingBody(roomID, "tomorrow at ten") },
			wantStatus: http.StatusUnprocessableEntity, wantCode: "validation_failed",
			wantFields: []string{"start:invalid_instant"},
		},
		{
			label:      "start absent",
			body:       func(roomID string) string { return `{"room_id":"` + roomID + `"}` },
			wantStatus: http.StatusUnprocessableEntity, wantCode: "validation_failed",
			wantFields: []string{"start:invalid_instant"},
		},
		{
			label:      "room_id absent",
			body:       func(string) string { return `{"start":"` + slotStartMonday1000 + `"}` },
			wantStatus: http.StatusUnprocessableEntity, wantCode: "validation_failed",
			wantFields: []string{"room_id:required"},
		},
		{
			label:      "room_id empty",
			body:       func(string) string { return bookingBody("", slotStartMonday1000) },
			wantStatus: http.StatusUnprocessableEntity, wantCode: "validation_failed",
			wantFields: []string{"room_id:required"},
		},
		{
			label:      "room_id absent and start without an offset",
			body:       func(string) string { return `{"start":"2026-11-30T10:00:00"}` },
			wantStatus: http.StatusUnprocessableEntity, wantCode: "validation_failed",
			wantFields: []string{"room_id:required", "start:invalid_instant"},
		},
		{
			label:      "body is not JSON",
			body:       func(string) string { return "room_id=" + "x" },
			wantStatus: http.StatusBadRequest, wantCode: "request_invalid",
		},
		{
			label: "unknown member",
			body: func(roomID string) string {
				return strings.TrimSuffix(bookingBody(roomID, slotStartMonday1000), "}") + `,"extra":1}`
			},
			wantStatus: http.StatusBadRequest, wantCode: "request_invalid",
		},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			rig := newRoomsRig(t)
			roomID := createdRoomID(t, rig, rig.adminToken(t), "Meeting", 2, roomHoursEveryDay)
			member := rig.memberToken(t)

			recorder := postBooking(rig, member, row.body(roomID))
			if recorder.Code != row.wantStatus {
				t.Fatalf("status = %d, want %d, body %s", recorder.Code, row.wantStatus, recorder.Body.String())
			}
			problem := decodeProblem(t, recorder.Body)
			if problem.Code != row.wantCode {
				t.Fatalf("code = %q, want %q", problem.Code, row.wantCode)
			}
			if got := fieldProblemList(problem.Errors); strings.Join(got, ",") != strings.Join(row.wantFields, ",") {
				t.Fatalf("errors = %v, want %v", got, row.wantFields)
			}
			if bookings := listedBookings(t, rig, member); len(bookings) != 0 {
				t.Fatalf("refused request stored a booking: %v", bookings)
			}
		})
	}
}

func fieldProblemList(fieldErrors []FieldError) []string {
	listed := make([]string, 0, len(fieldErrors))
	for _, fieldError := range fieldErrors {
		listed = append(listed, fieldError.Field+":"+fieldError.Code)
	}
	return listed
}
