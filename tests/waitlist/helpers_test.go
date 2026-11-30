package waitlist_test

import (
	"net/http"
	"sync"
	"testing"
	"time"

	"roombooking/tests/harness"
)

const (
	memberPassword        = "correct-horse-battery-staple"
	aliceEmail            = "alice@example.test"
	bobEmail              = "bob@example.test"
	carolEmail            = "carol@example.test"
	daveEmail             = "dave@example.test"
	hallName              = "Hall"
	shopName              = "Shop"
	officeOpenHour        = 8
	officeCloseHour       = 18
	lateCloseHour         = 22
	createdAtClock        = "2027-01-04T08:00:00+01:00"
	tuesdayDate           = "2027-01-05"
	tuesdayNineStart      = "2027-01-05T09:00:00+01:00"
	tuesdayNineEnd        = "2027-01-05T10:00:00+01:00"
	tuesdayTenStart       = "2027-01-05T10:00:00+01:00"
	tuesdayTenEnd         = "2027-01-05T11:00:00+01:00"
	tuesdayElevenStart    = "2027-01-05T11:00:00+01:00"
	tuesdayElevenEnd      = "2027-01-05T12:00:00+01:00"
	wednesdayTenStart     = "2027-01-06T10:00:00+01:00"
	wednesdayTenEnd       = "2027-01-06T11:00:00+01:00"
	saturdayBeyondHorizon = "2027-02-13T10:00:00+01:00"
	invalidFieldCode      = "invalid_field"
	invalidRequestCode    = "invalid_request"
	unauthenticatedCode   = "unauthenticated"
	methodNotAllowedCode  = "method_not_allowed"
	roomNotFoundCode      = "room_not_found"
	slotNotOnGridCode     = "slot_not_on_grid"
	slotStartedCode       = "slot_started"
	slotBeyondHorizonCode = "slot_beyond_horizon"
	outsideHoursCode      = "outside_opening_hours"
	alreadyBookedCode     = "already_booked_that_hour"
	seatsAvailableCode    = "seats_available"
	alreadyWaitingCode    = "already_waiting"
	slotFieldName         = "slot_start"
	allowPost             = "POST"
	allowGetHead          = "GET, HEAD"
	unprocessableStatus   = http.StatusUnprocessableEntity
	raceRounds            = 10
	raceSenders           = 2
)

type roomView struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type bookingRef struct {
	ID int64 `json:"id"`
}

type entryView struct {
	ID        int64  `json:"id"`
	RoomID    int64  `json:"room_id"`
	RoomName  string `json:"room_name"`
	SlotStart string `json:"slot_start"`
	SlotEnd   string `json:"slot_end"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

type myEntriesView struct {
	Entries []entryView `json:"entries"`
}

func officeHours() map[string]any {
	return weekdayHoursBetween(officeOpenHour, officeCloseHour)
}

func weekdayHoursBetween(open, close int) map[string]any {
	day := map[string]int{"open": open, "close": close}
	return map[string]any{"monday": day, "tuesday": day, "wednesday": day, "thursday": day, "friday": day}
}

func signedInMember(t *testing.T, instance *harness.Instance, email string) string {
	t.Helper()
	instance.SignUp(t, email, memberPassword)
	return instance.SignIn(t, email, memberPassword)
}

func signInAgain(t *testing.T, instance *harness.Instance, email string) string {
	t.Helper()
	return instance.SignIn(t, email, memberPassword)
}

func createRoom(t *testing.T, instance *harness.Instance, name string, capacity int, hours map[string]any) roomView {
	t.Helper()
	var room roomView
	instance.CreateRoom(t, instance.AdminToken(t), harness.RoomBody(t, name, capacity, hours)).RequireStatus(t, http.StatusCreated).Decode(t, &room)
	return room
}

func bookSlot(t *testing.T, instance *harness.Instance, token string, roomID int64, slotStart string) bookingRef {
	t.Helper()
	var booking bookingRef
	instance.Book(t, token, roomID, slotStart).RequireStatus(t, http.StatusCreated).Decode(t, &booking)
	return booking
}

func joinSlot(t *testing.T, instance *harness.Instance, token string, roomID int64, slotStart string) entryView {
	t.Helper()
	var entry entryView
	instance.JoinWaitlist(t, token, roomID, slotStart).RequireStatus(t, http.StatusCreated).Decode(t, &entry)
	return entry
}

func myEntries(t *testing.T, instance *harness.Instance, token string) []entryView {
	t.Helper()
	var mine myEntriesView
	instance.MyWaitlist(t, token).RequireStatus(t, http.StatusOK).Decode(t, &mine)
	return mine.Entries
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

func entrySlotStarts(entries []entryView) []string {
	starts := make([]string, 0, len(entries))
	for _, entry := range entries {
		starts = append(starts, entry.SlotStart)
	}
	return starts
}

func advanceClockTo(t *testing.T, instance *harness.Instance, raw string) {
	t.Helper()
	target := mustParseInstant(t, raw)
	instance.Clock.Advance(target.Sub(instance.Clock.Now()))
}

func mustParseInstant(t *testing.T, raw string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		t.Fatalf("parse %q: %v", raw, err)
	}
	return parsed
}

func sendAtOnce(t *testing.T, instance *harness.Instance, requests []harness.Request) []harness.Response {
	t.Helper()
	responses := make([]harness.Response, len(requests))
	errs := make([]error, len(requests))
	var senders sync.WaitGroup
	for index := range requests {
		senders.Go(func() {
			responses[index], errs[index] = instance.TryDo(requests[index])
		})
	}
	senders.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
	}
	return responses
}
