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
