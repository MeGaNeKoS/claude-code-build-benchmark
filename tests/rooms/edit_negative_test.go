package rooms_test

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"roombooking/tests/harness"
)

const (
	editNotAllowedCode    = "method_not_allowed"
	roomAllowHeader       = "GET, HEAD, PUT, DELETE"
	slotFullCode          = "slot_full"
	roomEditStrandsCode   = "room_edit_strands_bookings"
	wednesdayLaterDaySlot = "2027-01-13T11:00:00+01:00"
	wednesdayNineAMSlot   = "2027-01-06T09:00:00+01:00"
	raceRoomNameFormat    = "Race %d"
	raceEditCapacity      = 1
	raceInitialCapacity   = 2
	raceFirstDayOfMonth   = 5
	raceSlotHourClock     = "T11:00:00+01:00"
)

func editRequest(token, path, body string) harness.Request {
	return harness.Request{Method: http.MethodPut, Path: path, Authorization: harness.Bearer(token), Body: body}
}

func TestEditRefusalsLeaveTheRoomUnchanged(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	member := memberToken(t, instance)
	hall := createRoomWith(t, instance, admin, hallName, 2, hallHours())
	old := createRoomWith(t, instance, admin, oldName, 2, hallHours())
	instance.DeleteRoom(t, admin, old.ID).RequireStatus(t, http.StatusNoContent)
	before := readRoom(t, instance, member, hall.ID)
	hallPath := fmt.Sprintf("/rooms/%d", hall.ID)
	validBody := harness.RoomBody(t, hallName, 2, hallHours())
	rows := []struct {
		name    string
		request harness.Request
		status  int
		code    string
		field   string
	}{
		{name: "capacity 0", request: editRequest(admin, hallPath, harness.RoomBody(t, hallName, 0, hallHours())), status: http.StatusBadRequest, code: invalidFieldCode, field: capacityField},
		{name: "name of 101 characters", request: editRequest(admin, hallPath, harness.RoomBody(t, strings.Repeat("n", tooLongNameCharacters), 2, hallHours())), status: http.StatusBadRequest, code: invalidFieldCode, field: nameField},
		{name: "hour 25", request: editRequest(admin, hallPath, harness.RoomBody(t, hallName, 2, map[string]any{"monday": map[string]int{"open": 8, "close": 25}})), status: http.StatusBadRequest, code: invalidFieldCode, field: mondayHoursField},
		{name: "capacity missing", request: editRequest(admin, hallPath, harness.JSONBody(t, map[string]any{"name": hallName, "opening_hours": hallHours()})), status: http.StatusBadRequest, code: invalidRequestCode},
		{name: "unknown field", request: editRequest(admin, hallPath, harness.JSONBody(t, map[string]any{"name": hallName, "capacity": 2, "opening_hours": hallHours(), "colour": "red"})), status: http.StatusBadRequest, code: invalidRequestCode},
		{name: "member with a valid body", request: editRequest(member, hallPath, validBody), status: http.StatusForbidden, code: forbiddenCode},
		{name: "member with capacity 0", request: editRequest(member, hallPath, harness.RoomBody(t, hallName, 0, hallHours())), status: http.StatusBadRequest, code: invalidFieldCode, field: capacityField},
		{name: "no token", request: editRequest("", hallPath, validBody), status: http.StatusUnauthorized, code: unauthenticatedCode},
		{name: "id 999", request: editRequest(admin, "/rooms/999", validBody), status: http.StatusNotFound, code: roomNotFoundCode},
		{name: "id 0", request: editRequest(admin, "/rooms/0", validBody), status: http.StatusNotFound, code: roomNotFoundCode},
		{name: "id abc", request: editRequest(admin, "/rooms/abc", validBody), status: http.StatusNotFound, code: roomNotFoundCode},
		{name: "deleted room", request: editRequest(admin, fmt.Sprintf("/rooms/%d", old.ID), validBody), status: http.StatusNotFound, code: roomNotFoundCode},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			response := instance.Do(t, row.request)
			if row.field != "" {
				requireFirstFieldError(t, response.RequireFieldProblem(t, row.status, row.code), row.field)
			} else {
				response.RequireProblem(t, row.status, row.code)
			}
			if after := readRoom(t, instance, member, hall.ID); !reflect.DeepEqual(after, before) {
				t.Errorf("room reads %+v after the refusal, want %+v", after, before)
			}
		})
	}
}

func TestRenameToTakenNameIsRefused(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	member := memberToken(t, instance)
	createRoomWith(t, instance, admin, hallName, 2, hallHours())
	shop := createRoomWith(t, instance, admin, shopName, 2, hallHours())
	before := readRoom(t, instance, member, shop.ID)
	instance.EditRoom(t, admin, shop.ID, harness.RoomBody(t, "HALL", 2, hallHours())).RequireProblem(t, http.StatusConflict, roomNameTakenCode)
	if after := readRoom(t, instance, member, shop.ID); !reflect.DeepEqual(after, before) {
		t.Errorf("Shop reads %+v after the refusal, want %+v", after, before)
	}
}

func TestCapacityCutThatStrandsBookingsIsRefused(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	member := memberToken(t, instance)
	hall := createRoomWith(t, instance, admin, hallName, 3, harness.AlwaysOpenHours())
	first := signedInMember(t, instance, "first@example.test")
	second := signedInMember(t, instance, "second@example.test")
	third := signedInMember(t, instance, "third@example.test")
	fourth := signedInMember(t, instance, "fourth@example.test")
	bookSlot(t, instance, first, hall.ID, wednesdaySlotStart)
	bookSlot(t, instance, second, hall.ID, wednesdaySlotStart)
	bookSlot(t, instance, third, hall.ID, "2027-01-06T12:00:00+01:00")
	bookSlot(t, instance, third, hall.ID, wednesdayLaterDaySlot)
	bookSlot(t, instance, fourth, hall.ID, wednesdayLaterDaySlot)
	before := readRoom(t, instance, member, hall.ID)
	problem := instance.EditRoom(t, admin, hall.ID, harness.RoomBody(t, hallName, 1, harness.AlwaysOpenHours())).RequireProblem(t, http.StatusConflict, roomEditStrandsCode)
	if !strings.Contains(problem.Detail, wednesdaySlotStart) {
		t.Errorf("detail %q does not name the earliest stranded slot %s", problem.Detail, wednesdaySlotStart)
	}
	if strings.Contains(problem.Detail, wednesdayLaterDaySlot) {
		t.Errorf("detail %q names the later stranded slot %s", problem.Detail, wednesdayLaterDaySlot)
	}
	if after := readRoom(t, instance, member, hall.ID); !reflect.DeepEqual(after, before) {
		t.Errorf("room reads %+v after the refusal, want %+v", after, before)
	}
	instance.EditRoom(t, admin, hall.ID, harness.RoomBody(t, hallName, 2, harness.AlwaysOpenHours())).RequireStatus(t, http.StatusOK)
}

func TestHoursChangeThatStrandsABookingIsRefused(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	member := memberToken(t, instance)
	wednesdayHours := map[string]any{"wednesday": map[string]int{"open": 8, "close": 20}}
	hall := createRoomWith(t, instance, admin, hallName, 2, wednesdayHours)
	booker := signedInMember(t, instance, "booker@example.test")
	bookSlot(t, instance, booker, hall.ID, wednesdayNineAMSlot)
	before := readRoom(t, instance, member, hall.ID)
	rows := []struct {
		name  string
		hours map[string]any
	}{
		{name: "opening moved to 10", hours: map[string]any{"wednesday": map[string]int{"open": 10, "close": 20}}},
		{name: "wednesday closed", hours: map[string]any{"tuesday": map[string]int{"open": 8, "close": 20}}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			problem := instance.EditRoom(t, admin, hall.ID, harness.RoomBody(t, hallName, 2, row.hours)).RequireProblem(t, http.StatusConflict, roomEditStrandsCode)
			if !strings.Contains(problem.Detail, wednesdayNineAMSlot) {
				t.Errorf("detail %q does not name the stranded slot %s", problem.Detail, wednesdayNineAMSlot)
			}
			if after := readRoom(t, instance, member, hall.ID); !reflect.DeepEqual(after, before) {
				t.Errorf("room reads %+v after the refusal, want %+v", after, before)
			}
		})
	}
	instance.EditRoom(t, admin, hall.ID, harness.RoomBody(t, hallName, 2, map[string]any{"wednesday": map[string]int{"open": 9, "close": 20}})).RequireStatus(t, http.StatusOK)
}

func TestPostOnRoomPathIsNotAllowed(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	hall := createRoomWith(t, instance, admin, hallName, 2, hallHours())
	response := instance.Do(t, harness.Request{Method: http.MethodPost, Path: fmt.Sprintf("/rooms/%d", hall.ID), Authorization: harness.Bearer(admin), Body: harness.RoomBody(t, hallName, 2, hallHours())})
	response.RequireProblem(t, http.StatusMethodNotAllowed, editNotAllowedCode)
	if allow := response.Header.Get("Allow"); allow != roomAllowHeader {
		t.Errorf("Allow %q, want %q", allow, roomAllowHeader)
	}
}

type raceOutcome struct {
	edit    harness.Response
	editErr error
	book    harness.Response
	bookErr error
}

func TestCapacityCutRacingABookingNeverLeavesAnOverfullSlot(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	member := memberToken(t, instance)
	first := signedInMember(t, instance, "first@example.test")
	second := signedInMember(t, instance, "second@example.test")
	for round := range raceRounds {
		name := fmt.Sprintf(raceRoomNameFormat, round)
		slot := fmt.Sprintf("2027-01-%02d%s", raceFirstDayOfMonth+round, raceSlotHourClock)
		room := createRoomWith(t, instance, admin, name, raceInitialCapacity, harness.AlwaysOpenHours())
		bookSlot(t, instance, first, room.ID, slot)
		outcome := raceEditAgainstBooking(t, instance, admin, second, room.ID, name, slot)
		requireRaceOutcome(t, instance, member, room.ID, outcome, mustParseTime(t, slot))
	}
}

func raceEditAgainstBooking(t *testing.T, instance *harness.Instance, admin, second string, roomID int64, name, slot string) raceOutcome {
	t.Helper()
	editCall := harness.Request{Method: http.MethodPut, Path: fmt.Sprintf("/rooms/%d", roomID), Authorization: harness.Bearer(admin), Body: harness.RoomBody(t, name, raceEditCapacity, harness.AlwaysOpenHours())}
	bookCall := harness.BookingRequest(t, second, roomID, slot)
	var outcome raceOutcome
	var attempts sync.WaitGroup
	attempts.Go(func() {
		outcome.edit, outcome.editErr = instance.TryDo(editCall)
	})
	attempts.Go(func() {
		outcome.book, outcome.bookErr = instance.TryDo(bookCall)
	})
	attempts.Wait()
	if outcome.editErr != nil || outcome.bookErr != nil {
		t.Fatalf("race requests failed: edit %v, booking %v", outcome.editErr, outcome.bookErr)
	}
	return outcome
}

func requireRaceOutcome(t *testing.T, instance *harness.Instance, member string, roomID int64, outcome raceOutcome, slot time.Time) {
	t.Helper()
	editStatus, bookStatus := outcome.edit.Status, outcome.book.Status
	confirmed := instance.ConfirmedBookingsAt(t, roomID, slot)
	capacity := readRoom(t, instance, member, roomID).Capacity
	switch {
	case editStatus == http.StatusOK && bookStatus == http.StatusConflict:
		if code := outcome.book.Problem(t).Code; code != slotFullCode {
			t.Errorf("booking refused with %q, want %q", code, slotFullCode)
		}
		if confirmed != 1 || capacity != raceEditCapacity {
			t.Errorf("edit won: %d confirmed bookings and capacity %d, want 1 and %d", confirmed, capacity, raceEditCapacity)
		}
	case editStatus == http.StatusConflict && bookStatus == http.StatusCreated:
		if code := outcome.edit.Problem(t).Code; code != roomEditStrandsCode {
			t.Errorf("edit refused with %q, want %q", code, roomEditStrandsCode)
		}
		if confirmed != 2 || capacity != raceInitialCapacity {
			t.Errorf("booking won: %d confirmed bookings and capacity %d, want 2 and %d", confirmed, capacity, raceInitialCapacity)
		}
	default:
		t.Errorf("edit status %d with booking status %d, want edit 200 with booking 409, or edit 409 with booking 201", editStatus, bookStatus)
	}
}
