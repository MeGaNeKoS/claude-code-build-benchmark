package bookings_test

import (
	"fmt"
	"net/http"
	"testing"

	"roombooking/tests/harness"
)

const (
	dayPathFormat      = "/rooms/%s/days/%s"
	dayViewAllowHeader = "GET, HEAD"
	pastDate           = "2026-12-01"
)

func TestDayViewRefusesMalformedDates(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 3, harness.AlwaysOpenHours())
	member := signedInMember(t, instance, carolEmail)
	rows := []struct {
		name string
		date string
	}{
		{name: "February 30", date: "2027-02-30"},
		{name: "month without a leading zero", date: "2027-1-5"},
		{name: "compact form", date: "20270105"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			response := instance.Do(t, harness.Request{Method: http.MethodGet, Path: fmt.Sprintf(dayPathFormat, fmt.Sprint(hall.ID), row.date), Authorization: harness.Bearer(member)})
			requireFirstFieldError(t, response.RequireFieldProblem(t, http.StatusBadRequest, invalidFieldCode), "date")
		})
	}
}

func TestDayViewRefusesUnknownAndDeletedRooms(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	member := signedInMember(t, instance, carolEmail)
	gone := createRoom(t, instance, "Old", 3, harness.AlwaysOpenHours())
	instance.DeleteRoom(t, admin, gone.ID).RequireStatus(t, http.StatusNoContent)
	rows := []struct {
		name   string
		roomID string
	}{
		{name: "room 999", roomID: "999"},
		{name: "room 0", roomID: "0"},
		{name: "deleted room", roomID: fmt.Sprint(gone.ID)},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			instance.Do(t, harness.Request{Method: http.MethodGet, Path: fmt.Sprintf(dayPathFormat, row.roomID, tuesdayDate), Authorization: harness.Bearer(member)}).RequireProblem(t, http.StatusNotFound, roomNotFoundCode)
		})
	}
}

func TestDayViewRefusesAnonymousAndPostRequests(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 3, harness.AlwaysOpenHours())
	member := signedInMember(t, instance, carolEmail)
	t.Run("no token", func(t *testing.T) {
		instance.Do(t, harness.Request{Method: http.MethodGet, Path: fmt.Sprintf(dayPathFormat, fmt.Sprint(hall.ID), tuesdayDate)}).RequireProblem(t, http.StatusUnauthorized, unauthenticatedCode)
	})
	t.Run("POST", func(t *testing.T) {
		response := instance.Do(t, harness.Request{Method: http.MethodPost, Path: fmt.Sprintf(dayPathFormat, fmt.Sprint(hall.ID), tuesdayDate), Authorization: harness.Bearer(member)})
		response.RequireProblem(t, http.StatusMethodNotAllowed, methodNotAllowedCode)
		if allow := response.Header.Get("Allow"); allow != dayViewAllowHeader {
			t.Errorf("Allow %q, want %q", allow, dayViewAllowHeader)
		}
	})
}

func TestDayViewServesAPastDate(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 3, harness.AlwaysOpenHours())
	view := dayViewOf(t, instance, signedInMember(t, instance, carolEmail), hall.ID, pastDate)
	if view.Date != pastDate {
		t.Errorf("date %q, want %s", view.Date, pastDate)
	}
}
