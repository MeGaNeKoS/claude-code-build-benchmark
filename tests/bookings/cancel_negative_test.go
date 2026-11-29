package bookings

import (
	"fmt"
	"net/http"
	"reflect"
	"testing"
	"time"

	"roombooking/tests/testapp"
)

const (
	bookingNotFoundCode  = "booking_not_found"
	bookingCancelledCode = "booking_cancelled"
	slotStartedCode      = "slot_started"
	missingBookingID     = 987654
	nonNumericBookingID  = "abc"
	callerOwner          = "owner"
	callerOther          = "other"
	callerAdmin          = "admin"
	callerAnonymous      = "anonymous"
	targetBooked         = "booked"
	targetMissing        = "missing"
	targetNonNumeric     = "non-numeric"
)

const refusalSlotStart = "2026-01-01T10:00:00Z"

var refusalSlotInstant = time.Date(2026, time.January, 1, 10, 0, 0, 0, time.UTC)

var cancelRefusalCases = []struct {
	name       string
	caller     string
	target     string
	precancel  bool
	clockAt    time.Time
	wantStatus int
	wantCode   string
	standing   string
}{
	{name: "another member's booking", caller: callerOther, target: targetBooked, wantStatus: http.StatusNotFound, wantCode: bookingNotFoundCode, standing: bookingStatusKept},
	{name: "admin cancelling a member's booking", caller: callerAdmin, target: targetBooked, wantStatus: http.StatusNotFound, wantCode: bookingNotFoundCode, standing: bookingStatusKept},
	{name: "missing id", caller: callerOwner, target: targetMissing, wantStatus: http.StatusNotFound, wantCode: bookingNotFoundCode, standing: bookingStatusKept},
	{name: "non numeric id", caller: callerOwner, target: targetNonNumeric, wantStatus: http.StatusNotFound, wantCode: bookingNotFoundCode, standing: bookingStatusKept},
	{name: "no token", caller: callerAnonymous, target: targetBooked, wantStatus: unauthorizedStatus, wantCode: authorizationCode, standing: bookingStatusKept},
	{name: "already cancelled", caller: callerOwner, target: targetBooked, precancel: true, wantStatus: http.StatusConflict, wantCode: bookingCancelledCode, standing: bookingStatusCancelled},
	{name: "slot starts at the clock", caller: callerOwner, target: targetBooked, clockAt: refusalSlotInstant, wantStatus: http.StatusConflict, wantCode: slotStartedCode, standing: bookingStatusKept},
}

func TestCancelRefusals(t *testing.T) {
	t.Parallel()
	for _, tc := range cancelRefusalCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			program, baseURL, admin := startedProgram(t, testapp.Options{})
			owner := testapp.MemberToken(t, baseURL, "owner@example.com")
			other := testapp.MemberToken(t, baseURL, "other@example.com")
			roomID := createRoom(t, baseURL, admin, "Refusal room", 1, hoursEveryDay(openHour, closeHour))
			booked := decodeBooking(t, bookRoom(t, baseURL, owner, roomID, refusalSlotStart))
			if tc.precancel {
				if got := cancelBooking(t, baseURL, owner, booked.ID); got.status != http.StatusOK {
					t.Fatalf("precancel: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
				}
			}
			if !tc.clockAt.IsZero() {
				program.Clock.Set(tc.clockAt)
			}

			got := send(t, http.MethodPost, baseURL+cancelTargetPath(tc.target, booked.ID), callerToken(tc.caller, owner, other, admin), nil)

			if got.status != tc.wantStatus {
				t.Fatalf("cancel: status = %d, want %d; body %s", got.status, tc.wantStatus, got.body)
			}
			if code := decodeProblem(t, got).Code; code != tc.wantCode {
				t.Errorf("code = %q, want %q", code, tc.wantCode)
			}
			if rows := countRows(t, program.DatabasePath, "SELECT COUNT(*) FROM bookings WHERE id = ? AND status = ?", booked.ID, tc.standing); rows != 1 {
				t.Errorf("booking %d is not %q after the refusal", booked.ID, tc.standing)
			}
		})
	}
}

func TestCancelNotFoundAnswersOneBody(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startedProgram(t, testapp.Options{})
	owner := testapp.MemberToken(t, baseURL, "owner@example.com")
	other := testapp.MemberToken(t, baseURL, "other@example.com")
	roomID := createRoom(t, baseURL, admin, "Not found room", 1, hoursEveryDay(openHour, closeHour))
	booked := decodeBooking(t, bookRoom(t, baseURL, owner, roomID, slotStart))
	attempts := []struct {
		caller string
		target string
	}{
		{callerOther, targetBooked},
		{callerAdmin, targetBooked},
		{callerOwner, targetMissing},
		{callerOwner, targetNonNumeric},
	}
	bodies := make([]map[string]any, 0, len(attempts))
	for _, attempt := range attempts {
		got := send(t, http.MethodPost, baseURL+cancelTargetPath(attempt.target, booked.ID), callerToken(attempt.caller, owner, other, admin), nil)
		if got.status != http.StatusNotFound {
			t.Fatalf("%s cancelling %s: status = %d, want %d; body %s", attempt.caller, attempt.target, got.status, http.StatusNotFound, got.body)
		}
		if code := decodeProblem(t, got).Code; code != bookingNotFoundCode {
			t.Errorf("%s cancelling %s: code = %q, want %q", attempt.caller, attempt.target, code, bookingNotFoundCode)
		}
		bodies = append(bodies, problemWithoutRequestMembers(t, got.body))
	}
	for index, body := range bodies[1:] {
		if !reflect.DeepEqual(body, bodies[0]) {
			t.Errorf("refusal %d body = %v, want %v", index+1, body, bodies[0])
		}
	}
}

func cancelTargetPath(target string, bookingID int64) string {
	switch target {
	case targetMissing:
		return cancelPath(missingBookingID)
	case targetNonNumeric:
		return fmt.Sprintf("%s/%s/cancel", bookingsPath, nonNumericBookingID)
	default:
		return cancelPath(bookingID)
	}
}

func callerToken(caller, owner, other, admin string) string {
	switch caller {
	case callerOwner:
		return owner
	case callerOther:
		return other
	case callerAdmin:
		return admin
	default:
		return ""
	}
}
