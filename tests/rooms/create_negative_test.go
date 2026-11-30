package rooms_test

import (
	"net/http"
	"strings"
	"testing"

	"roombooking/tests/harness"
)

const (
	invalidFieldCode      = "invalid_field"
	forbiddenCode         = "forbidden"
	unauthenticatedCode   = "unauthenticated"
	roomNameTakenCode     = "room_name_taken"
	roomNotFoundCode      = "room_not_found"
	nameField             = "name"
	capacityField         = "capacity"
	mondayHoursField      = "opening_hours.monday"
	fundayHoursField      = "opening_hours.funday"
	tooLongNameCharacters = 101
	tooManyCapacity       = 501
)

func TestCreateRoomRefusesInvalidFields(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	rows := []struct {
		name     string
		roomName string
		capacity int
		hours    map[string]any
		field    string
	}{
		{name: "empty name", roomName: "", capacity: 5, hours: hallHours(), field: nameField},
		{name: "name of 101 characters", roomName: strings.Repeat("n", tooLongNameCharacters), capacity: 5, hours: hallHours(), field: nameField},
		{name: "capacity 0", roomName: hallName, capacity: 0, hours: hallHours(), field: capacityField},
		{name: "capacity 501", roomName: hallName, capacity: tooManyCapacity, hours: hallHours(), field: capacityField},
		{name: "weekday key funday with hours", roomName: hallName, capacity: 5, hours: map[string]any{"funday": map[string]int{"open": 8, "close": 20}}, field: fundayHoursField},
		{name: "weekday key funday with null", roomName: hallName, capacity: 5, hours: map[string]any{"funday": nil}, field: fundayHoursField},
		{name: "hour 25", roomName: hallName, capacity: 5, hours: map[string]any{"monday": map[string]int{"open": 8, "close": 25}}, field: mondayHoursField},
		{name: "open equal to close", roomName: hallName, capacity: 5, hours: map[string]any{"monday": map[string]int{"open": 8, "close": 8}}, field: mondayHoursField},
		{name: "open after close", roomName: hallName, capacity: 5, hours: map[string]any{"monday": map[string]int{"open": 20, "close": 8}}, field: mondayHoursField},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			body := harness.RoomBody(t, row.roomName, row.capacity, row.hours)
			response := instance.CreateRoom(t, instance.AdminToken(t), body)
			problem := response.RequireFieldProblem(t, http.StatusBadRequest, invalidFieldCode)
			requireFirstFieldError(t, problem, row.field)
		})
	}
}

func TestCreateRoomRequiresAnAdmin(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	body := harness.RoomBody(t, hallName, 5, hallHours())
	t.Run("member", func(t *testing.T) {
		instance.CreateRoom(t, memberToken(t, instance), body).RequireProblem(t, http.StatusForbidden, forbiddenCode)
	})
	t.Run("no token", func(t *testing.T) {
		instance.Do(t, harness.Request{Method: http.MethodPost, Path: "/rooms", Body: body}).RequireProblem(t, http.StatusUnauthorized, unauthenticatedCode)
	})
}

func TestCreateRoomRefusesNameTakenIgnoringCase(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	instance.CreateRoom(t, instance.AdminToken(t), harness.RoomBody(t, hallName, 5, hallHours())).RequireStatus(t, http.StatusCreated)
	rows := []string{"hall", "HALL"}
	for _, name := range rows {
		t.Run(name, func(t *testing.T) {
			instance.CreateRoom(t, instance.AdminToken(t), harness.RoomBody(t, name, 5, hallHours())).RequireProblem(t, http.StatusConflict, roomNameTakenCode)
		})
	}
}

func TestUnknownRoomIsNotFound(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	token := memberToken(t, instance)
	rows := []string{"/rooms/999", "/rooms/0", "/rooms/abc"}
	for _, path := range rows {
		t.Run(path, func(t *testing.T) {
			instance.Do(t, harness.Request{Method: http.MethodGet, Path: path, Authorization: harness.Bearer(token)}).RequireProblem(t, http.StatusNotFound, roomNotFoundCode)
		})
	}
}

func requireFirstFieldError(t *testing.T, problem harness.Problem, field string) {
	t.Helper()
	if len(problem.Errors) == 0 {
		t.Fatalf("errors is empty, want a first error naming %q", field)
	}
	if got := problem.Errors[0].Field; got != field {
		t.Errorf("first error field %q, want %q", got, field)
	}
}
