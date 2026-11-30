package waitlist_test

import (
	"fmt"
	"net/http"
	"testing"

	"roombooking/tests/harness"
)

const (
	nowSlotStart        = "2027-01-04T08:00:00+01:00"
	beforeNowSlotStart  = "2027-01-04T07:00:00+01:00"
	offGridSlotStart    = "2027-01-05T10:30:00+01:00"
	closedHourSlotStart = "2027-01-05T19:00:00+01:00"
	waitlistPathLiteral = "/waitlist"
	meWaitlistLiteral   = "/me/waitlist"
)

type joinFixture struct {
	instance *harness.Instance
	hall     roomView
	shop     roomView
	bob      string
	alice    string
	holder   bookingRef
}

func newJoinFixture(t *testing.T) joinFixture {
	t.Helper()
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 1, officeHours())
	shop := createRoom(t, instance, shopName, 1, officeHours())
	bob := signedInMember(t, instance, bobEmail)
	alice := signedInMember(t, instance, aliceEmail)
	holder := bookSlot(t, instance, bob, hall.ID, tuesdayTenStart)
	return joinFixture{instance: instance, hall: hall, shop: shop, bob: bob, alice: alice, holder: holder}
}

func TestJoinRefusesWhenASeatIsFree(t *testing.T) {
	t.Run("nobody holds the slot", func(t *testing.T) {
		instance := harness.Start(t, harness.Options{})
		hall := createRoom(t, instance, hallName, 1, officeHours())
		alice := signedInMember(t, instance, aliceEmail)
		instance.JoinWaitlist(t, alice, hall.ID, tuesdayTenStart).RequireProblem(t, http.StatusConflict, seatsAvailableCode)
	})
	t.Run("the holder cancelled", func(t *testing.T) {
		fixture := newJoinFixture(t)
		fixture.instance.CancelBooking(t, fixture.bob, fixture.holder.ID).RequireStatus(t, http.StatusOK)
		fixture.instance.JoinWaitlist(t, fixture.alice, fixture.hall.ID, tuesdayTenStart).RequireProblem(t, http.StatusConflict, seatsAvailableCode)
	})
}

type refusalRow struct {
	name    string
	prepare func(t *testing.T, fixture joinFixture) (int64, string)
	status  int
	code    string
}

func TestJoinRefusalsAddNoWaitlistRow(t *testing.T) {
	rows := []refusalRow{
		{
			name:    "off the hour grid",
			prepare: func(t *testing.T, f joinFixture) (int64, string) { return f.hall.ID, offGridSlotStart },
			status:  unprocessableStatus,
			code:    slotNotOnGridCode,
		},
		{
			name:    "start equal to now",
			prepare: func(t *testing.T, f joinFixture) (int64, string) { return f.hall.ID, nowSlotStart },
			status:  unprocessableStatus,
			code:    slotStartedCode,
		},
		{
			name:    "start before now",
			prepare: func(t *testing.T, f joinFixture) (int64, string) { return f.hall.ID, beforeNowSlotStart },
			status:  unprocessableStatus,
			code:    slotStartedCode,
		},
		{
			name:    "beyond the 30 day horizon",
			prepare: func(t *testing.T, f joinFixture) (int64, string) { return f.hall.ID, saturdayBeyondHorizon },
			status:  unprocessableStatus,
			code:    slotBeyondHorizonCode,
		},
		{
			name:    "room 999",
			prepare: func(t *testing.T, f joinFixture) (int64, string) { return 999, tuesdayTenStart },
			status:  http.StatusNotFound,
			code:    roomNotFoundCode,
		},
		{
			name:    "room 0",
			prepare: func(t *testing.T, f joinFixture) (int64, string) { return 0, tuesdayTenStart },
			status:  http.StatusNotFound,
			code:    roomNotFoundCode,
		},
		{
			name: "deleted room",
			prepare: func(t *testing.T, f joinFixture) (int64, string) {
				gone := createRoom(t, f.instance, "Gone", 1, officeHours())
				f.instance.DeleteRoom(t, f.instance.AdminToken(t), gone.ID).RequireStatus(t, http.StatusNoContent)
				return gone.ID, tuesdayTenStart
			},
			status: http.StatusNotFound,
			code:   roomNotFoundCode,
		},
		{
			name:    "closed hour",
			prepare: func(t *testing.T, f joinFixture) (int64, string) { return f.hall.ID, closedHourSlotStart },
			status:  unprocessableStatus,
			code:    outsideHoursCode,
		},
		{
			name: "alice holds a confirmed booking at that hour",
			prepare: func(t *testing.T, f joinFixture) (int64, string) {
				bookSlot(t, f.instance, f.alice, f.shop.ID, tuesdayTenStart)
				return f.hall.ID, tuesdayTenStart
			},
			status: http.StatusConflict,
			code:   alreadyBookedCode,
		},
		{
			name: "alice already waits for that room and slot",
			prepare: func(t *testing.T, f joinFixture) (int64, string) {
				joinSlot(t, f.instance, f.alice, f.hall.ID, tuesdayTenStart)
				return f.hall.ID, tuesdayTenStart
			},
			status: http.StatusConflict,
			code:   alreadyWaitingCode,
		},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			fixture := newJoinFixture(t)
			roomID, slotStart := row.prepare(t, fixture)
			before := fixture.instance.WaitlistEntryCount(t)
			fixture.instance.JoinWaitlist(t, fixture.alice, roomID, slotStart).RequireProblem(t, row.status, row.code)
			if after := fixture.instance.WaitlistEntryCount(t); after != before {
				t.Errorf("waitlist entries %d after refusal, want %d", after, before)
			}
		})
	}
}

func TestJoinChecksRunInTheFeatureBriefOrder(t *testing.T) {
	t.Run("deleted room at an off grid hour is slot_not_on_grid", func(t *testing.T) {
		fixture := newJoinFixture(t)
		gone := createRoom(t, fixture.instance, "Gone", 1, officeHours())
		fixture.instance.DeleteRoom(t, fixture.instance.AdminToken(t), gone.ID).RequireStatus(t, http.StatusNoContent)
		fixture.instance.JoinWaitlist(t, fixture.alice, gone.ID, offGridSlotStart).RequireProblem(t, unprocessableStatus, slotNotOnGridCode)
	})
	t.Run("started slot in room 999 is slot_started", func(t *testing.T) {
		fixture := newJoinFixture(t)
		fixture.instance.JoinWaitlist(t, fixture.alice, 999, beforeNowSlotStart).RequireProblem(t, unprocessableStatus, slotStartedCode)
	})
	t.Run("room 999 at a closed hour is room_not_found", func(t *testing.T) {
		fixture := newJoinFixture(t)
		fixture.instance.JoinWaitlist(t, fixture.alice, 999, closedHourSlotStart).RequireProblem(t, http.StatusNotFound, roomNotFoundCode)
	})
	t.Run("closed hour where alice holds a booking in a room open to 22 is outside_opening_hours", func(t *testing.T) {
		fixture := newJoinFixture(t)
		late := createRoom(t, fixture.instance, "Late", 5, weekdayHoursBetween(officeOpenHour, lateCloseHour))
		bookSlot(t, fixture.instance, fixture.alice, late.ID, closedHourSlotStart)
		fixture.instance.JoinWaitlist(t, fixture.alice, fixture.hall.ID, closedHourSlotStart).RequireProblem(t, unprocessableStatus, outsideHoursCode)
	})
	t.Run("held booking at the hour while already waiting is already_booked_that_hour", func(t *testing.T) {
		fixture := newJoinFixture(t)
		joinSlot(t, fixture.instance, fixture.alice, fixture.hall.ID, tuesdayTenStart)
		bookSlot(t, fixture.instance, fixture.alice, fixture.shop.ID, tuesdayTenStart)
		fixture.instance.JoinWaitlist(t, fixture.alice, fixture.hall.ID, tuesdayTenStart).RequireProblem(t, http.StatusConflict, alreadyBookedCode)
	})
}

func TestJoinBodyErrors(t *testing.T) {
	fixture := newJoinFixture(t)
	rows := []struct {
		name string
		body map[string]any
	}{
		{name: "room_id missing", body: map[string]any{"slot_start": tuesdayTenStart}},
		{name: "room_id as a string", body: map[string]any{"room_id": "1", "slot_start": tuesdayTenStart}},
		{name: "unknown field", body: map[string]any{"room_id": fixture.hall.ID, "slot_start": tuesdayTenStart, "position": 1}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			request := harness.Request{Method: http.MethodPost, Path: waitlistPathLiteral, Authorization: harness.Bearer(fixture.alice), Body: harness.JSONBody(t, row.body)}
			fixture.instance.Do(t, request).RequireProblem(t, http.StatusBadRequest, invalidRequestCode)
		})
	}
	t.Run("slot_start not RFC 3339", func(t *testing.T) {
		body := harness.JSONBody(t, map[string]any{"room_id": fixture.hall.ID, "slot_start": "2027-01-05 10:00"})
		request := harness.Request{Method: http.MethodPost, Path: waitlistPathLiteral, Authorization: harness.Bearer(fixture.alice), Body: body}
		requireFirstFieldError(t, fixture.instance.Do(t, request).RequireFieldProblem(t, http.StatusBadRequest, invalidFieldCode), slotFieldName)
	})
}

func TestJoinNeedsATokenAndPostOnly(t *testing.T) {
	fixture := newJoinFixture(t)
	t.Run("no token", func(t *testing.T) {
		body := harness.JSONBody(t, map[string]any{"room_id": fixture.hall.ID, "slot_start": tuesdayTenStart})
		fixture.instance.Do(t, harness.Request{Method: http.MethodPost, Path: waitlistPathLiteral, Body: body}).RequireProblem(t, http.StatusUnauthorized, unauthenticatedCode)
	})
	t.Run("GET /waitlist", func(t *testing.T) {
		response := fixture.instance.Do(t, harness.Request{Method: http.MethodGet, Path: waitlistPathLiteral, Authorization: harness.Bearer(fixture.alice)})
		response.RequireProblem(t, http.StatusMethodNotAllowed, methodNotAllowedCode)
		if allow := response.Header.Get("Allow"); allow != allowPost {
			t.Errorf("Allow %q, want %q", allow, allowPost)
		}
	})
}

func TestConcurrentJoinsOfOneSlotLeaveOneEntry(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 1, officeHours())
	bob := signedInMember(t, instance, bobEmail)
	alice := signedInMember(t, instance, aliceEmail)
	for round := range raceRounds {
		slotStart := fmt.Sprintf("2027-01-05T%02d:00:00+01:00", officeOpenHour+round)
		bookSlot(t, instance, bob, hall.ID, slotStart)
		requests := make([]harness.Request, raceSenders)
		for index := range requests {
			requests[index] = harness.WaitlistRequest(t, alice, hall.ID, slotStart)
		}
		responses := sendAtOnce(t, instance, requests)
		created, refused := 0, 0
		for _, response := range responses {
			switch response.Status {
			case http.StatusCreated:
				created++
			case http.StatusConflict:
				if response.Problem(t).Code == alreadyWaitingCode {
					refused++
				}
			}
		}
		if created != 1 || refused != 1 {
			t.Errorf("round %d: got %d created and %d already_waiting, want 1 and 1", round, created, refused)
		}
		if rows := instance.WaitlistRowsAt(t, hall.ID, mustParseInstant(t, slotStart)); len(rows) != 1 {
			t.Errorf("round %d: %d waitlist rows, want 1", round, len(rows))
		}
	}
}
