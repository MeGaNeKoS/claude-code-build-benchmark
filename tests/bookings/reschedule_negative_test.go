package bookings_test

import (
	"fmt"
	"net/http"
	"testing"

	"roombooking/tests/harness"
)

const (
	sameSlotCode          = "same_slot"
	reschedulePathFormat  = "/bookings/%d/reschedule"
	tightName             = "Tight"
	tightStart            = "2027-01-05T16:00:00+01:00"
	offGridStart          = "2027-01-05T14:30:00+01:00"
	closedHourStart       = "2027-01-05T07:00:00+01:00"
	startedAtNowSlotStart = "2027-01-04T08:00:00+01:00"
)

type refusalRow struct {
	name    string
	prepare func(t *testing.T, fixture rescheduleFixture) (int64, string)
	status  int
	code    string
}

func requireListedAs(t *testing.T, instance *harness.Instance, token string, bookingID int64, roomName string, slotStart string) {
	t.Helper()
	listed := myBookings(t, instance, token)
	for _, booking := range listed {
		if booking.ID != bookingID {
			continue
		}
		if booking.RoomName != roomName || booking.SlotStart != slotStart || booking.Status != "confirmed" {
			t.Errorf("booking %+v, want room %s at %s confirmed", booking, roomName, slotStart)
		}
		return
	}
	t.Errorf("booking %d missing from list %+v", bookingID, listed)
}

func requireHallBookingUnchanged(t *testing.T, fixture rescheduleFixture) {
	t.Helper()
	requireListedAs(t, fixture.instance, fixture.alice, fixture.booked.ID, hallName, tuesdaySlotStart)
}

func TestRescheduleRefusalsLeaveTheBookingUnchanged(t *testing.T) {
	rows := []refusalRow{
		{
			name:    "off the hour grid",
			prepare: func(t *testing.T, fixture rescheduleFixture) (int64, string) { return fixture.hall.ID, offGridStart },
			status:  unprocessableStatus,
			code:    slotNotOnGridCode,
		},
		{
			name: "start at now",
			prepare: func(t *testing.T, fixture rescheduleFixture) (int64, string) {
				return fixture.hall.ID, startedAtNowSlotStart
			},
			status: unprocessableStatus,
			code:   slotStartedCode,
		},
		{
			name: "beyond 30 days",
			prepare: func(t *testing.T, fixture rescheduleFixture) (int64, string) {
				return fixture.hall.ID, saturdayBeyondHorizon
			},
			status: unprocessableStatus,
			code:   slotBeyondHorizonCode,
		},
		{
			name:    "room 999",
			prepare: func(t *testing.T, fixture rescheduleFixture) (int64, string) { return 999, rescheduleTargetStart },
			status:  http.StatusNotFound,
			code:    roomNotFoundCode,
		},
		{
			name: "deleted room",
			prepare: func(t *testing.T, fixture rescheduleFixture) (int64, string) {
				gone := createRoom(t, fixture.instance, "Gone", 5, harness.AlwaysOpenHours())
				fixture.instance.DeleteRoom(t, fixture.instance.AdminToken(t), gone.ID).RequireStatus(t, http.StatusNoContent)
				return gone.ID, rescheduleTargetStart
			},
			status: http.StatusNotFound,
			code:   roomNotFoundCode,
		},
		{
			name: "closed hour",
			prepare: func(t *testing.T, fixture rescheduleFixture) (int64, string) {
				office := createRoom(t, fixture.instance, "Office", 5, weekdayHours())
				return office.ID, closedHourStart
			},
			status: unprocessableStatus,
			code:   outsideHoursCode,
		},
		{
			name: "hour where alice holds another booking",
			prepare: func(t *testing.T, fixture rescheduleFixture) (int64, string) {
				bookSlot(t, fixture.instance, fixture.alice, fixture.shop.ID, rescheduleTargetStart)
				return fixture.hall.ID, rescheduleTargetStart
			},
			status: http.StatusConflict,
			code:   alreadyBookedCode,
		},
		{
			name: "full slot",
			prepare: func(t *testing.T, fixture rescheduleFixture) (int64, string) {
				tight := createRoom(t, fixture.instance, tightName, 1, harness.AlwaysOpenHours())
				bob := signedInMember(t, fixture.instance, bobEmail)
				bookSlot(t, fixture.instance, bob, tight.ID, tightStart)
				return tight.ID, tightStart
			},
			status: http.StatusConflict,
			code:   slotFullCode,
		},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			fixture := newRescheduleFixture(t)
			roomID, slotStart := row.prepare(t, fixture)
			fixture.instance.Reschedule(t, fixture.alice, fixture.booked.ID, roomID, slotStart).RequireProblem(t, row.status, row.code)
			requireHallBookingUnchanged(t, fixture)
		})
	}
}

func TestRescheduleRefusesOthersBookingsAndMissingIDs(t *testing.T) {
	fixture := newRescheduleFixture(t)
	instance := fixture.instance
	bob := signedInMember(t, instance, bobEmail)
	body := harness.JSONBody(t, map[string]any{"room_id": fixture.shop.ID, "slot_start": rescheduleTargetStart})
	rows := []struct {
		name  string
		token string
		path  string
	}{
		{name: "another member", token: bob, path: fmt.Sprintf(reschedulePathFormat, fixture.booked.ID)},
		{name: "the admin", token: instance.AdminToken(t), path: fmt.Sprintf(reschedulePathFormat, fixture.booked.ID)},
		{name: "id 999", token: fixture.alice, path: bookingsPath + "/999/reschedule"},
		{name: "id abc", token: fixture.alice, path: bookingsPath + "/abc/reschedule"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			request := harness.Request{Method: http.MethodPost, Path: row.path, Authorization: harness.Bearer(row.token), Body: body}
			instance.Do(t, request).RequireProblem(t, http.StatusNotFound, bookingNotFoundCode)
			requireHallBookingUnchanged(t, fixture)
		})
	}
}

func TestRescheduleRefusesCancelledAndStartedBookings(t *testing.T) {
	t.Run("cancelled booking", func(t *testing.T) {
		fixture := newRescheduleFixture(t)
		fixture.instance.CancelBooking(t, fixture.alice, fixture.booked.ID).RequireStatus(t, http.StatusOK)
		fixture.instance.Reschedule(t, fixture.alice, fixture.booked.ID, fixture.shop.ID, rescheduleTargetStart).RequireProblem(t, http.StatusConflict, bookingCancelledCode)
	})
	t.Run("slot already started", func(t *testing.T) {
		fixture := newRescheduleFixture(t)
		advanceClockTo(t, fixture.instance, tuesdaySlotStart)
		token := signInAgain(t, fixture.instance, aliceEmail)
		fixture.instance.Reschedule(t, token, fixture.booked.ID, fixture.shop.ID, rescheduleTargetStart).RequireProblem(t, unprocessableStatus, slotStartedCode)
		requireListedAs(t, fixture.instance, token, fixture.booked.ID, hallName, tuesdaySlotStart)
	})
}

func TestRescheduleBodyErrors(t *testing.T) {
	fixture := newRescheduleFixture(t)
	rows := []struct {
		name string
		body map[string]any
		code string
	}{
		{name: "room_id missing", body: map[string]any{"slot_start": rescheduleTargetStart}, code: invalidRequestCode},
		{name: "unknown field", body: map[string]any{"room_id": fixture.shop.ID, "slot_start": rescheduleTargetStart, "seats": 2}, code: invalidRequestCode},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			fixture.instance.Do(t, rescheduleRequestWithBody(t, fixture, harness.JSONBody(t, row.body))).RequireProblem(t, http.StatusBadRequest, row.code)
		})
	}
	t.Run("slot_start not RFC 3339", func(t *testing.T) {
		body := harness.JSONBody(t, map[string]any{"room_id": fixture.shop.ID, "slot_start": "2027-01-05 14:00"})
		response := fixture.instance.Do(t, rescheduleRequestWithBody(t, fixture, body))
		requireFirstFieldError(t, response.RequireFieldProblem(t, http.StatusBadRequest, invalidFieldCode), slotFieldName)
	})
}

func rescheduleRequestWithBody(t *testing.T, fixture rescheduleFixture, body string) harness.Request {
	t.Helper()
	return harness.Request{Method: http.MethodPost, Path: fmt.Sprintf(reschedulePathFormat, fixture.booked.ID), Authorization: harness.Bearer(fixture.alice), Body: body}
}

func TestRescheduleCheckOrder(t *testing.T) {
	t.Run("cancelled booking moved off the grid is booking_cancelled", func(t *testing.T) {
		fixture := newRescheduleFixture(t)
		fixture.instance.CancelBooking(t, fixture.alice, fixture.booked.ID).RequireStatus(t, http.StatusOK)
		fixture.instance.Reschedule(t, fixture.alice, fixture.booked.ID, fixture.shop.ID, offGridStart).RequireProblem(t, http.StatusConflict, bookingCancelledCode)
	})
	t.Run("started booking moved into a full slot is slot_started", func(t *testing.T) {
		fixture := newRescheduleFixture(t)
		tight := createRoom(t, fixture.instance, tightName, 1, harness.AlwaysOpenHours())
		bob := signedInMember(t, fixture.instance, bobEmail)
		bookSlot(t, fixture.instance, bob, tight.ID, tightStart)
		advanceClockTo(t, fixture.instance, tuesdaySlotStart)
		token := signInAgain(t, fixture.instance, aliceEmail)
		fixture.instance.Reschedule(t, token, fixture.booked.ID, tight.ID, tightStart).RequireProblem(t, unprocessableStatus, slotStartedCode)
	})
	t.Run("same slot where the only seat is alice's own booking is same_slot", func(t *testing.T) {
		fixture := newRescheduleFixture(t)
		solo := createRoom(t, fixture.instance, "Solo", 1, harness.AlwaysOpenHours())
		fixture.instance.CancelBooking(t, fixture.alice, fixture.booked.ID).RequireStatus(t, http.StatusOK)
		own := bookSlot(t, fixture.instance, fixture.alice, solo.ID, tuesdaySlotStart)
		fixture.instance.Reschedule(t, fixture.alice, own.ID, solo.ID, tuesdaySlotStart).RequireProblem(t, unprocessableStatus, sameSlotCode)
	})
}

func TestRescheduleRequiresATokenAndPostOnly(t *testing.T) {
	fixture := newRescheduleFixture(t)
	path := fmt.Sprintf(reschedulePathFormat, fixture.booked.ID)
	t.Run("no token", func(t *testing.T) {
		fixture.instance.Do(t, harness.Request{Method: http.MethodPost, Path: path}).RequireProblem(t, http.StatusUnauthorized, unauthenticatedCode)
	})
	t.Run("GET", func(t *testing.T) {
		response := fixture.instance.Do(t, harness.Request{Method: http.MethodGet, Path: path, Authorization: harness.Bearer(fixture.alice)})
		response.RequireProblem(t, http.StatusMethodNotAllowed, methodNotAllowedCode)
		if allow := response.Header.Get("Allow"); allow != postAllowHeader {
			t.Errorf("Allow %q, want %q", allow, postAllowHeader)
		}
	})
}

func TestConcurrentReschedulesRaceForTheLastSeat(t *testing.T) {
	fixture := newRescheduleFixture(t)
	instance := fixture.instance
	tight := createRoom(t, instance, tightName, 1, harness.AlwaysOpenHours())
	bob := signedInMember(t, instance, bobEmail)
	bobBooked := bookSlot(t, instance, bob, fixture.shop.ID, tuesdaySlotStart)
	responses := sendAtOnce(t, instance, []harness.Request{
		harness.RescheduleRequest(t, fixture.alice, fixture.booked.ID, tight.ID, tightStart),
		harness.RescheduleRequest(t, bob, bobBooked.ID, tight.ID, tightStart),
	})
	moved, refused := 0, 0
	for _, response := range responses {
		switch response.Status {
		case http.StatusOK:
			moved++
		case http.StatusConflict:
			if response.Problem(t).Code == slotFullCode {
				refused++
			}
		}
	}
	if moved != 1 || refused != 1 {
		t.Fatalf("got %d moved and %d slot_full, want 1 and 1", moved, refused)
	}
	if responses[0].Status == http.StatusOK {
		requireListedAs(t, instance, bob, bobBooked.ID, shopName, tuesdaySlotStart)
	} else {
		requireHallBookingUnchanged(t, fixture)
	}
	if taken := seatsTakenAt(t, instance, fixture.alice, tight.ID, tuesdayDate, tightStart); taken != 1 {
		t.Errorf("tight seats taken %d at 16:00, want 1", taken)
	}
}

func TestConcurrentRescheduleAndBookingRaceForOneSeat(t *testing.T) {
	fixture := newRescheduleFixture(t)
	instance := fixture.instance
	tight := createRoom(t, instance, tightName, 1, harness.AlwaysOpenHours())
	carol := signedInMember(t, instance, carolEmail)
	responses := sendAtOnce(t, instance, []harness.Request{
		harness.RescheduleRequest(t, fixture.alice, fixture.booked.ID, tight.ID, tightStart),
		harness.BookingRequest(t, carol, tight.ID, tightStart),
	})
	rescheduled := responses[0].Status == http.StatusOK
	booked := responses[1].Status == http.StatusCreated
	if rescheduled == booked {
		t.Fatalf("reschedule status %d and booking status %d, want exactly one success", responses[0].Status, responses[1].Status)
	}
	if taken := seatsTakenAt(t, instance, fixture.alice, tight.ID, tuesdayDate, tightStart); taken != 1 {
		t.Errorf("tight seats taken %d at 16:00, want 1", taken)
	}
	if rescheduled {
		requireListedAs(t, instance, fixture.alice, fixture.booked.ID, tightName, tightStart)
		if carolListed := myBookings(t, instance, carol); len(carolListed) != 0 {
			t.Errorf("carol lists %+v, want no booking after losing the seat", carolListed)
		}
		return
	}
	requireHallBookingUnchanged(t, fixture)
	if responses[0].Problem(t).Code != slotFullCode {
		t.Errorf("reschedule refused with %+v, want slot_full", responses[0].Problem(t))
	}
}
