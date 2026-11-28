package rest

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"roombooking/services/booking"
)

func TestToAppErrorMapsBookingRefusals(t *testing.T) {
	rows := []struct {
		label    string
		err      error
		wantCode string
		wantHTTP int
	}{
		{label: "storage busy", err: booking.ErrStorageBusy, wantCode: "storage_unavailable", wantHTTP: http.StatusServiceUnavailable},
		{label: "room name taken", err: booking.ErrRoomNameTaken, wantCode: "room_name_taken", wantHTTP: http.StatusConflict},
		{label: "room not found", err: booking.ErrRoomNotFound, wantCode: "room_not_found", wantHTTP: http.StatusNotFound},
		{label: "validation", err: &booking.ValidationError{Fields: []booking.FieldProblem{{Field: "name", Code: "name_length"}}}, wantCode: "validation_failed", wantHTTP: http.StatusUnprocessableEntity},
		{label: "slot not on hour", err: booking.ErrSlotNotOnHour, wantCode: "slot_not_on_hour", wantHTTP: http.StatusUnprocessableEntity},
		{label: "slot closed", err: booking.ErrSlotClosed, wantCode: "slot_closed", wantHTTP: http.StatusUnprocessableEntity},
		{label: "slot started", err: booking.ErrSlotStarted, wantCode: "slot_started", wantHTTP: http.StatusUnprocessableEntity},
		{label: "slot too far ahead", err: booking.ErrSlotTooFarAhead, wantCode: "slot_too_far_ahead", wantHTTP: http.StatusUnprocessableEntity},
		{label: "already booked this hour", err: booking.ErrAlreadyBookedThisHour, wantCode: "already_booked_this_hour", wantHTTP: http.StatusConflict},
		{label: "slot full", err: booking.ErrSlotFull, wantCode: "slot_full", wantHTTP: http.StatusConflict},
		{label: "booking not found", err: booking.ErrBookingNotFound, wantCode: "booking_not_found", wantHTTP: http.StatusNotFound},
		{label: "booking cancelled", err: booking.ErrBookingCancelled, wantCode: "booking_cancelled", wantHTTP: http.StatusConflict},
		{label: "reschedule unchanged", err: booking.ErrRescheduleUnchanged, wantCode: "reschedule_unchanged", wantHTTP: http.StatusUnprocessableEntity},
		{label: "slot has free seats", err: booking.ErrSlotHasFreeSeats, wantCode: "slot_has_free_seats", wantHTTP: http.StatusConflict},
		{label: "already waiting", err: booking.ErrAlreadyWaiting, wantCode: "already_waiting", wantHTTP: http.StatusConflict},
		{label: "entry not found", err: booking.ErrEntryNotFound, wantCode: "entry_not_found", wantHTTP: http.StatusNotFound},
		{label: "entry not waiting", err: booking.ErrEntryNotWaiting, wantCode: "entry_not_waiting", wantHTTP: http.StatusConflict},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			recorder := httptest.NewRecorder()

			WriteProblem(recorder, testRequestID, row.err)

			if recorder.Code != row.wantHTTP {
				t.Fatalf("status = %d, want %d", recorder.Code, row.wantHTTP)
			}
			if problem := decodeProblem(t, recorder.Body); problem.Code != row.wantCode {
				t.Fatalf("code = %q, want %q", problem.Code, row.wantCode)
			}
		})
	}
}

func TestFieldProblemDetailsCoverBookingFieldCodes(t *testing.T) {
	for _, code := range []string{"invalid_instant", "required", "invalid_date", "before_from", "range_too_long"} {
		if fieldProblemDetails[code] == "" {
			t.Fatalf("field code %q has no detail in fieldProblemDetails", code)
		}
	}
}
