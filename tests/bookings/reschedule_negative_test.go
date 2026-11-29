package bookings

import (
	"net/http"
	"testing"
	"time"

	"roombooking/tests/testapp"
)

const (
	roomCurrent      = "current"
	roomSecond       = "second"
	roomMissing      = "missing"
	roomZero         = "zero"
	seatHeldByCaller = "held by caller"
	seatFull         = "full"
	missingRoomID    = 987654
	sameSlotCode     = "same_slot"
	startNotHourCode = "start_not_on_the_hour"
	beyondWindowCode = "beyond_booking_window"
	outsideHoursCode = "outside_opening_hours"
)

var rescheduleRefusalCases = []struct {
	name       string
	caller     string
	target     string
	precancel  bool
	clockAt    time.Time
	room       string
	start      string
	seat       string
	wantStatus int
	wantCode   string
	standing   string
}{
	{name: "body with a zero room id", caller: callerOwner, target: targetBooked, room: roomZero, start: "2026-01-01T11:00:00Z", wantStatus: http.StatusUnprocessableEntity, wantCode: validationCode, standing: bookingStatusKept},
	{name: "start not on the hour", caller: callerOwner, target: targetBooked, room: roomSecond, start: "2026-01-01T11:30:00Z", wantStatus: http.StatusUnprocessableEntity, wantCode: startNotHourCode, standing: bookingStatusKept},
	{name: "another member's booking", caller: callerOther, target: targetBooked, room: roomSecond, start: "2026-01-01T11:00:00Z", wantStatus: http.StatusNotFound, wantCode: bookingNotFoundCode, standing: bookingStatusKept},
	{name: "admin moving a member's booking", caller: callerAdmin, target: targetBooked, room: roomSecond, start: "2026-01-01T11:00:00Z", wantStatus: http.StatusNotFound, wantCode: bookingNotFoundCode, standing: bookingStatusKept},
	{name: "missing booking", caller: callerOwner, target: targetMissing, room: roomSecond, start: "2026-01-01T11:00:00Z", wantStatus: http.StatusNotFound, wantCode: bookingNotFoundCode, standing: bookingStatusKept},
	{name: "cancelled booking", caller: callerOwner, target: targetBooked, precancel: true, room: roomSecond, start: "2026-01-01T11:00:00Z", wantStatus: http.StatusConflict, wantCode: bookingCancelledCode, standing: bookingStatusCancelled},
	{name: "current slot has started", caller: callerOwner, target: targetBooked, clockAt: refusalSlotInstant, room: roomSecond, start: "2026-01-01T11:00:00Z", wantStatus: http.StatusConflict, wantCode: slotStartedCode, standing: bookingStatusKept},
	{name: "same room and slot", caller: callerOwner, target: targetBooked, room: roomCurrent, start: refusalSlotStart, wantStatus: http.StatusUnprocessableEntity, wantCode: sameSlotCode, standing: bookingStatusKept},
	{name: "target room missing", caller: callerOwner, target: targetBooked, room: roomMissing, start: "2026-01-01T11:00:00Z", wantStatus: http.StatusNotFound, wantCode: roomNotFoundCode, standing: bookingStatusKept},
	{name: "target slot has started", caller: callerOwner, target: targetBooked, room: roomSecond, start: "2026-01-01T09:00:00Z", wantStatus: http.StatusUnprocessableEntity, wantCode: slotStartedCode, standing: bookingStatusKept},
	{name: "target beyond the booking window", caller: callerOwner, target: targetBooked, room: roomSecond, start: "2026-02-15T10:00:00Z", wantStatus: http.StatusUnprocessableEntity, wantCode: beyondWindowCode, standing: bookingStatusKept},
	{name: "target outside opening hours", caller: callerOwner, target: targetBooked, room: roomSecond, start: "2026-01-02T20:00:00Z", wantStatus: http.StatusUnprocessableEntity, wantCode: outsideHoursCode, standing: bookingStatusKept},
	{name: "person already holds the target hour", caller: callerOwner, target: targetBooked, room: roomSecond, start: "2026-01-01T11:00:00Z", seat: seatHeldByCaller, wantStatus: http.StatusConflict, wantCode: alreadyBookedCode, standing: bookingStatusKept},
	{name: "target slot is full", caller: callerOwner, target: targetBooked, room: roomSecond, start: "2026-01-01T11:00:00Z", seat: seatFull, wantStatus: http.StatusConflict, wantCode: slotFullCode, standing: bookingStatusKept},
	{name: "no token", caller: callerAnonymous, target: targetBooked, room: roomSecond, start: "2026-01-01T11:00:00Z", wantStatus: unauthorizedStatus, wantCode: authorizationCode, standing: bookingStatusKept},
}

func TestRescheduleRefusals(t *testing.T) {
	t.Parallel()
	for _, tc := range rescheduleRefusalCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			program, baseURL, admin := startedProgram(t, testapp.Options{})
			owner := testapp.MemberToken(t, baseURL, "owner@example.com")
			other := testapp.MemberToken(t, baseURL, "other@example.com")
			current := createRoom(t, baseURL, admin, "Current room", 1, hoursEveryDay(openHour, closeHour))
			second := createRoom(t, baseURL, admin, "Second room", 1, hoursEveryDay(openHour, closeHour))
			booked := decodeBooking(t, bookRoom(t, baseURL, owner, current, refusalSlotStart))
			switch tc.seat {
			case seatHeldByCaller:
				if got := bookRoom(t, baseURL, owner, second, "2026-01-01T11:00:00Z"); got.status != http.StatusCreated {
					t.Fatalf("hold target hour: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
				}
			case seatFull:
				if got := bookRoom(t, baseURL, other, second, "2026-01-01T11:00:00Z"); got.status != http.StatusCreated {
					t.Fatalf("fill target slot: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
				}
			}
			if tc.precancel {
				if got := cancelBooking(t, baseURL, owner, booked.ID); got.status != http.StatusOK {
					t.Fatalf("precancel: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
				}
			}
			if !tc.clockAt.IsZero() {
				program.Clock.Set(tc.clockAt)
			}

			got := rescheduleBooking(t, baseURL, callerToken(tc.caller, owner, other, admin), rescheduleTargetID(tc.target, booked.ID), marshal(t, bookingBody(rescheduleRoomID(tc.room, current, second), tc.start)))

			if got.status != tc.wantStatus {
				t.Fatalf("reschedule: status = %d, want %d; body %s", got.status, tc.wantStatus, got.body)
			}
			if code := decodeProblem(t, got).Code; code != tc.wantCode {
				t.Errorf("code = %q, want %q", code, tc.wantCode)
			}
			if rows := countRows(t, program.DatabasePath, "SELECT COUNT(*) FROM bookings WHERE id = ? AND room_id = ? AND slot_start = ? AND status = ?", booked.ID, current, refusalSlotInstant.Unix(), tc.standing); rows != 1 {
				t.Errorf("booking %d is not unchanged in room %d at %s with status %q", booked.ID, current, refusalSlotStart, tc.standing)
			}
		})
	}
}

func rescheduleTargetID(target string, bookingID int64) int64 {
	if target == targetMissing {
		return missingBookingID
	}
	return bookingID
}

func rescheduleRoomID(selector string, current, second int64) int64 {
	switch selector {
	case roomCurrent:
		return current
	case roomSecond:
		return second
	case roomMissing:
		return missingRoomID
	default:
		return 0
	}
}
