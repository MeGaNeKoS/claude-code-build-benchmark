package rooms_test

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"roombooking/tests/harness"
)

const (
	hallName          = "Hall"
	memberEmail       = "member@example.test"
	memberPassword    = "correct-horse-battery-staple"
	maxNameCharacters = 100
	maxCapacity       = 500
	minCapacity       = 1
)

type hourRangeView struct {
	Open  int `json:"open"`
	Close int `json:"close"`
}

type roomView struct {
	ID           int64                     `json:"id"`
	Name         string                    `json:"name"`
	Capacity     int                       `json:"capacity"`
	OpeningHours map[string]*hourRangeView `json:"opening_hours"`
}

type roomListView struct {
	Rooms []roomView `json:"rooms"`
}

func hallHours() map[string]any {
	return map[string]any{"monday": map[string]int{"open": 8, "close": 20}}
}

func memberToken(t *testing.T, instance *harness.Instance) string {
	t.Helper()
	instance.SignUp(t, memberEmail, memberPassword)
	return instance.SignIn(t, memberEmail, memberPassword)
}

func deleteRoom(t *testing.T, instance *harness.Instance, adminToken string, id int64) {
	t.Helper()
	instance.Do(t, harness.Request{Method: http.MethodDelete, Path: fmt.Sprintf("/rooms/%d", id), Authorization: harness.Bearer(adminToken)}).RequireStatus(t, http.StatusNoContent)
}

func TestCreatedRoomReadsBackWithItsHoursForAMember(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	var created roomView
	instance.CreateRoom(t, instance.AdminToken(t), harness.RoomBody(t, hallName, 5, hallHours())).RequireStatus(t, http.StatusCreated).Decode(t, &created)
	if created.ID <= 0 {
		t.Errorf("id %d, want a positive id", created.ID)
	}
	assertHall(t, created)
	var read roomView
	instance.Do(t, harness.Request{Method: http.MethodGet, Path: fmt.Sprintf("/rooms/%d", created.ID), Authorization: harness.Bearer(memberToken(t, instance))}).RequireStatus(t, http.StatusOK).Decode(t, &read)
	if !reflect.DeepEqual(read, created) {
		t.Errorf("read back %+v, want the created room %+v", read, created)
	}
}

func assertHall(t *testing.T, room roomView) {
	t.Helper()
	if room.Name != hallName || room.Capacity != 5 {
		t.Errorf("name %q capacity %d, want %q and 5", room.Name, room.Capacity, hallName)
	}
	monday := room.OpeningHours["monday"]
	if monday == nil || monday.Open != 8 || monday.Close != 20 {
		t.Errorf("monday %+v, want 8 to 20", monday)
	}
	for day, hours := range room.OpeningHours {
		if day != "monday" && hours != nil {
			t.Errorf("%s is %+v, want null", day, hours)
		}
	}
	if len(room.OpeningHours) != 7 {
		t.Errorf("opening_hours holds %d weekdays, want 7", len(room.OpeningHours))
	}
}

func TestAcceptedBoundsCreateRooms(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	wholeDay := map[string]any{"monday": map[string]int{"open": 0, "close": 24}}
	lastHour := map[string]any{"monday": map[string]int{"open": 23, "close": 24}}
	rows := []struct {
		label    string
		name     string
		capacity int
		hours    map[string]any
	}{
		{label: "name of 1 character", name: "H", capacity: 5, hours: hallHours()},
		{label: "name of 100 characters", name: strings.Repeat("n", maxNameCharacters), capacity: 5, hours: hallHours()},
		{label: "capacity 1", name: "Minimum", capacity: minCapacity, hours: hallHours()},
		{label: "capacity 500", name: "Maximum", capacity: maxCapacity, hours: hallHours()},
		{label: "hours 0 to 24", name: "Whole day", capacity: 5, hours: wholeDay},
		{label: "hours 23 to 24", name: "Last hour", capacity: 5, hours: lastHour},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			instance.CreateRoom(t, instance.AdminToken(t), harness.RoomBody(t, row.name, row.capacity, row.hours)).RequireStatus(t, http.StatusCreated)
		})
	}
}

func TestCreatedNameIsStoredTrimmed(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	var created roomView
	instance.CreateRoom(t, instance.AdminToken(t), harness.RoomBody(t, "  Hall  ", 5, hallHours())).RequireStatus(t, http.StatusCreated).Decode(t, &created)
	var read roomView
	instance.Do(t, harness.Request{Method: http.MethodGet, Path: fmt.Sprintf("/rooms/%d", created.ID), Authorization: harness.Bearer(memberToken(t, instance))}).RequireStatus(t, http.StatusOK).Decode(t, &read)
	if read.Name != hallName {
		t.Errorf("read back name %q, want %q", read.Name, hallName)
	}
}

func TestDeletedRoomsNameCanBeTakenAgain(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	var hall roomView
	instance.CreateRoom(t, admin, harness.RoomBody(t, hallName, 5, hallHours())).RequireStatus(t, http.StatusCreated).Decode(t, &hall)
	deleteRoom(t, instance, admin, hall.ID)
	instance.CreateRoom(t, admin, harness.RoomBody(t, hallName, 5, hallHours())).RequireStatus(t, http.StatusCreated)
}
