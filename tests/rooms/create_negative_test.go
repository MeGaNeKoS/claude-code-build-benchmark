package rooms_test

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"roombooking/tests/harness"
)

const (
	invalidFieldCode      = "invalid_field"
	invalidRequestCode    = "invalid_request"
	forbiddenCode         = "forbidden"
	unauthenticatedCode   = "unauthenticated"
	roomNameTakenCode     = "room_name_taken"
	roomNotFoundCode      = "room_not_found"
	nameField             = "name"
	capacityField         = "capacity"
	weekdayKeysField      = "opening_hours"
	mondayHoursField      = "opening_hours.monday"
	fundayHoursField      = "opening_hours.funday"
	tooLongNameCharacters = 101
	tooManyCapacity       = 501
	raceRounds            = 10
	raceAttempts          = 2
)

type raceResult struct {
	response harness.Response
	err      error
}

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
		{name: "name of only spaces", roomName: "   ", capacity: 5, hours: hallHours(), field: nameField},
		{name: "name of 101 characters", roomName: strings.Repeat("n", tooLongNameCharacters), capacity: 5, hours: hallHours(), field: nameField},
		{name: "capacity 0", roomName: hallName, capacity: 0, hours: hallHours(), field: capacityField},
		{name: "capacity 501", roomName: hallName, capacity: tooManyCapacity, hours: hallHours(), field: capacityField},
		{name: "weekday key funday with hours", roomName: hallName, capacity: 5, hours: map[string]any{"funday": map[string]int{"open": 8, "close": 20}}, field: fundayHoursField},
		{name: "weekday key funday with null", roomName: hallName, capacity: 5, hours: map[string]any{"funday": nil}, field: fundayHoursField},
		{name: "weekday key of 10 characters", roomName: hallName, capacity: 5, hours: map[string]any{"wednesdays": map[string]int{"open": 8, "close": 20}}, field: weekdayKeysField},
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

func TestCreateRoomRefusesMalformedBodies(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	rows := []struct {
		name string
		body map[string]any
	}{
		{name: "name missing", body: map[string]any{"capacity": 5, "opening_hours": hallHours()}},
		{name: "capacity missing", body: map[string]any{"name": hallName, "opening_hours": hallHours()}},
		{name: "monday without close", body: map[string]any{"name": hallName, "capacity": 5, "opening_hours": map[string]any{"monday": map[string]int{"open": 8}}}},
		{name: "capacity 2.5", body: map[string]any{"name": hallName, "capacity": 2.5, "opening_hours": hallHours()}},
		{name: "unknown field", body: map[string]any{"name": hallName, "capacity": 5, "opening_hours": hallHours(), "colour": "red"}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			instance.CreateRoom(t, instance.AdminToken(t), harness.JSONBody(t, row.body)).RequireProblem(t, http.StatusBadRequest, invalidRequestCode)
		})
	}
}

func TestMemberShapeErrorIsReportedBeforeAdminCheck(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	body := harness.RoomBody(t, hallName, 0, hallHours())
	problem := instance.CreateRoom(t, memberToken(t, instance), body).RequireFieldProblem(t, http.StatusBadRequest, invalidFieldCode)
	requireFirstFieldError(t, problem, capacityField)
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

func TestCreateRoomRefusesNameTaken(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	instance.CreateRoom(t, admin, harness.RoomBody(t, hallName, 5, hallHours())).RequireStatus(t, http.StatusCreated)
	rows := []struct {
		name     string
		roomName string
	}{
		{name: "lowercase", roomName: "hall"},
		{name: "uppercase", roomName: "HALL"},
		{name: "padded with spaces", roomName: " Hall "},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			instance.CreateRoom(t, admin, harness.RoomBody(t, row.roomName, 5, hallHours())).RequireProblem(t, http.StatusConflict, roomNameTakenCode)
		})
	}
}

func TestConcurrentCreatesOfOneNameCreateOneRoom(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := harness.Bearer(instance.AdminToken(t))
	for round := range raceRounds {
		name := fmt.Sprintf("Race %d", round)
		body := harness.RoomBody(t, name, 5, hallHours())
		results := make([]raceResult, raceAttempts)
		var attempts sync.WaitGroup
		for attempt := range results {
			attempts.Go(func() {
				response, err := instance.TryDo(harness.Request{Method: http.MethodPost, Path: "/rooms", Authorization: admin, Body: body})
				results[attempt] = raceResult{response: response, err: err}
			})
		}
		attempts.Wait()
		requireOneCreatedOneTaken(t, results)
		if count := countRoomsNamed(t, instance, admin, name); count != 1 {
			t.Errorf("round %d: %d rooms named %q listed, want 1", round, count, name)
		}
	}
}

func requireOneCreatedOneTaken(t *testing.T, results []raceResult) {
	t.Helper()
	created, taken := 0, 0
	for _, result := range results {
		if result.err != nil {
			t.Fatalf("request failed: %v", result.err)
		}
		switch result.response.Status {
		case http.StatusCreated:
			created++
		case http.StatusConflict:
			taken++
			if code := result.response.Problem(t).Code; code != roomNameTakenCode {
				t.Errorf("conflict code %q, want %q", code, roomNameTakenCode)
			}
		default:
			t.Errorf("status %d, want 201 or 409", result.response.Status)
		}
	}
	if created != 1 || taken != 1 {
		t.Errorf("%d created and %d taken, want 1 and 1", created, taken)
	}
}

func countRoomsNamed(t *testing.T, instance *harness.Instance, authorization, name string) int {
	t.Helper()
	var list roomListView
	instance.Do(t, harness.Request{Method: http.MethodGet, Path: "/rooms", Authorization: authorization}).RequireStatus(t, http.StatusOK).Decode(t, &list)
	count := 0
	for _, room := range list.Rooms {
		if room.Name == name {
			count++
		}
	}
	return count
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
