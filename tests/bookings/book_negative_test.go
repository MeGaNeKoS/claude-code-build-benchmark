package bookings_test

import (
	"net/http"
	"testing"

	"roombooking/tests/harness"
)

const (
	unknownRoomID           = 999
	zeroRoomID              = 0
	tuesdayEightAM          = "2027-01-05T08:00:00+01:00"
	tuesdayNineteenHour     = "2027-01-05T19:00:00+01:00"
	tuesdayTwentyHour       = "2027-01-05T20:00:00+01:00"
	tuesdaySevenAM          = "2027-01-05T07:00:00+01:00"
	saturdayTenAM           = "2027-01-09T10:00:00+01:00"
	todayEightAM            = "2027-01-04T08:00:00+01:00"
	todaySevenAM            = "2027-01-04T07:00:00+01:00"
	todayNineAM             = "2027-01-04T09:00:00+01:00"
	thirtyDaysOnEightAM     = "2027-02-03T08:00:00+01:00"
	thirtyDaysOnNineAM      = "2027-02-03T09:00:00+01:00"
	tuesdayHalfPastTen      = "2027-01-05T10:30:00+01:00"
	tuesdayTenOneSecond     = "2027-01-05T10:00:01+01:00"
	tuesdayTenHalfSecond    = "2027-01-05T10:00:00.5+01:00"
	tuesdayZuluHalfPastNine = "2027-01-05T09:30:00Z"
	saturdayBeyondHorizon   = "2027-02-13T10:00:00+01:00"
	unprocessableStatus     = http.StatusUnprocessableEntity
	bookingsPath            = "/bookings"
	postAllowHeader         = "POST"
	methodNotAllowedCode    = "method_not_allowed"
)

type bookingRow struct {
	name   string
	slot   string
	status int
	code   string
}

func TestBookingTimingBoundaries(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 5, harness.AlwaysOpenHours())
	member := signedInMember(t, instance, "member@example.test")
	rows := []bookingRow{
		{name: "08:00 today, equal to now", slot: todayEightAM, status: unprocessableStatus, code: slotStartedCode},
		{name: "07:00 today", slot: todaySevenAM, status: unprocessableStatus, code: slotStartedCode},
		{name: "09:00 today", slot: todayNineAM, status: http.StatusCreated},
		{name: "exactly 30 calendar days", slot: thirtyDaysOnEightAM, status: http.StatusCreated},
		{name: "one hour past 30 calendar days", slot: thirtyDaysOnNineAM, status: unprocessableStatus, code: slotBeyondHorizonCode},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			requireBookingRow(t, instance, member, hall.ID, row)
		})
	}
}

func TestBookingGridRows(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 5, harness.AlwaysOpenHours())
	member := signedInMember(t, instance, "member@example.test")
	rows := []bookingRow{
		{name: "10:30 local", slot: tuesdayHalfPastTen, status: unprocessableStatus, code: slotNotOnGridCode},
		{name: "10:00:01 local", slot: tuesdayTenOneSecond, status: unprocessableStatus, code: slotNotOnGridCode},
		{name: "10:00:00.5 local", slot: tuesdayTenHalfSecond, status: unprocessableStatus, code: slotNotOnGridCode},
		{name: "09:30 UTC, 10:30 Berlin", slot: tuesdayZuluHalfPastNine, status: unprocessableStatus, code: slotNotOnGridCode},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			requireBookingRow(t, instance, member, hall.ID, row)
		})
	}
}

func TestBookingOpeningHoursRows(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	office := createRoom(t, instance, "Office", 5, weekdayHours())
	member := signedInMember(t, instance, "member@example.test")
	rows := []bookingRow{
		{name: "tuesday 08:00", slot: tuesdayEightAM, status: http.StatusCreated},
		{name: "tuesday 19:00", slot: tuesdayNineteenHour, status: http.StatusCreated},
		{name: "tuesday 20:00, at close", slot: tuesdayTwentyHour, status: unprocessableStatus, code: outsideHoursCode},
		{name: "tuesday 07:00, before open", slot: tuesdaySevenAM, status: unprocessableStatus, code: outsideHoursCode},
		{name: "saturday 10:00, closed day", slot: saturdayTenAM, status: unprocessableStatus, code: outsideHoursCode},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			requireBookingRow(t, instance, member, office.ID, row)
		})
	}
}

func requireBookingRow(t *testing.T, instance *harness.Instance, token string, roomID int64, row bookingRow) {
	t.Helper()
	response := instance.Book(t, token, roomID, row.slot)
	if row.status == http.StatusCreated {
		response.RequireStatus(t, http.StatusCreated)
		return
	}
	response.RequireProblem(t, row.status, row.code)
}

func TestBookingRoomRefusals(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	member := signedInMember(t, instance, "member@example.test")
	deleted := createRoom(t, instance, "Old", 5, harness.AlwaysOpenHours())
	instance.DeleteRoom(t, admin, deleted.ID).RequireStatus(t, http.StatusNoContent)
	rows := []struct {
		name   string
		roomID int64
	}{
		{name: "room 999", roomID: unknownRoomID},
		{name: "room 0", roomID: zeroRoomID},
		{name: "deleted room", roomID: deleted.ID},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			instance.Book(t, member, row.roomID, tuesdaySlotStart).RequireProblem(t, http.StatusNotFound, roomNotFoundCode)
		})
	}
}

func TestBookingRefusalOrder(t *testing.T) {
	rows := []struct {
		name   string
		status int
		code   string
		setup  func(t *testing.T, instance *harness.Instance, member string) (roomID int64, slot string)
	}{
		{
			name:   "off grid start in a deleted room",
			status: unprocessableStatus,
			code:   slotNotOnGridCode,
			setup: func(t *testing.T, instance *harness.Instance, member string) (int64, string) {
				gone := createRoom(t, instance, "Gone", 5, harness.AlwaysOpenHours())
				instance.DeleteRoom(t, instance.AdminToken(t), gone.ID).RequireStatus(t, http.StatusNoContent)
				return gone.ID, tuesdayHalfPastTen
			},
		},
		{
			name:   "started slot in an unknown room",
			status: unprocessableStatus,
			code:   slotStartedCode,
			setup: func(t *testing.T, instance *harness.Instance, member string) (int64, string) {
				return unknownRoomID, todaySevenAM
			},
		},
		{
			name:   "beyond horizon slot outside opening hours",
			status: unprocessableStatus,
			code:   slotBeyondHorizonCode,
			setup: func(t *testing.T, instance *harness.Instance, member string) (int64, string) {
				office := createRoom(t, instance, "Office", 5, weekdayHours())
				return office.ID, saturdayBeyondHorizon
			},
		},
		{
			name:   "unknown room at a closed hour",
			status: http.StatusNotFound,
			code:   roomNotFoundCode,
			setup: func(t *testing.T, instance *harness.Instance, member string) (int64, string) {
				return unknownRoomID, saturdayTenAM
			},
		},
		{
			name:   "closed hour the caller already holds elsewhere",
			status: unprocessableStatus,
			code:   outsideHoursCode,
			setup: func(t *testing.T, instance *harness.Instance, member string) (int64, string) {
				elsewhere := createRoom(t, instance, "Elsewhere", 5, harness.AlwaysOpenHours())
				bookSlot(t, instance, member, elsewhere.ID, tuesdayTwentyHour)
				office := createRoom(t, instance, "Office", 5, weekdayHours())
				return office.ID, tuesdayTwentyHour
			},
		},
		{
			name:   "full slot the caller already holds in another room",
			status: http.StatusConflict,
			code:   alreadyBookedCode,
			setup: func(t *testing.T, instance *harness.Instance, member string) (int64, string) {
				other := signedInMember(t, instance, "other@example.test")
				full := createRoom(t, instance, "Full", 1, harness.AlwaysOpenHours())
				bookSlot(t, instance, other, full.ID, tuesdaySlotStart)
				elsewhere := createRoom(t, instance, "Elsewhere", 5, harness.AlwaysOpenHours())
				bookSlot(t, instance, member, elsewhere.ID, tuesdaySlotStart)
				return full.ID, tuesdaySlotStart
			},
		},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			instance := harness.Start(t, harness.Options{})
			member := signedInMember(t, instance, "caller@example.test")
			roomID, slot := row.setup(t, instance, member)
			instance.Book(t, member, roomID, slot).RequireProblem(t, row.status, row.code)
		})
	}
}

func TestBookingBodyErrors(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 5, harness.AlwaysOpenHours())
	member := harness.Bearer(signedInMember(t, instance, "member@example.test"))
	rows := []struct {
		name string
		body map[string]any
		code string
	}{
		{name: "room_id missing", body: map[string]any{"slot_start": tuesdaySlotStart}, code: invalidRequestCode},
		{name: "room_id as a string", body: map[string]any{"room_id": "1", "slot_start": tuesdaySlotStart}, code: invalidRequestCode},
		{name: "unknown field", body: map[string]any{"room_id": hall.ID, "slot_start": tuesdaySlotStart, "seats": 2}, code: invalidRequestCode},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			request := harness.Request{Method: http.MethodPost, Path: bookingsPath, Authorization: member, Body: harness.JSONBody(t, row.body)}
			instance.Do(t, request).RequireProblem(t, http.StatusBadRequest, row.code)
		})
	}
	t.Run("slot_start tomorrow", func(t *testing.T) {
		body := harness.JSONBody(t, map[string]any{"room_id": hall.ID, "slot_start": "tomorrow"})
		response := instance.Do(t, harness.Request{Method: http.MethodPost, Path: bookingsPath, Authorization: member, Body: body})
		requireFirstFieldError(t, response.RequireFieldProblem(t, http.StatusBadRequest, invalidFieldCode), slotFieldName)
	})
	t.Run("no token", func(t *testing.T) {
		body := harness.JSONBody(t, map[string]any{"room_id": hall.ID, "slot_start": tuesdaySlotStart})
		instance.Do(t, harness.Request{Method: http.MethodPost, Path: bookingsPath, Body: body}).RequireProblem(t, http.StatusUnauthorized, unauthenticatedCode)
	})
	t.Run("GET /bookings", func(t *testing.T) {
		response := instance.Do(t, harness.Request{Method: http.MethodGet, Path: bookingsPath, Authorization: member})
		response.RequireProblem(t, http.StatusMethodNotAllowed, methodNotAllowedCode)
		if allow := response.Header.Get("Allow"); allow != postAllowHeader {
			t.Errorf("Allow %q, want %q", allow, postAllowHeader)
		}
	})
}
