package rest

import (
	"net/http"
	"testing"
)

func TestDayViewRefusesUnknownRoom(t *testing.T) {
	rig := newRoomsRig(t)

	recorder := dayViewRecorder(rig, rig.memberToken(t), "no-such-room", "date=2026-11-30")
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404, body %s", recorder.Code, recorder.Body.String())
	}
	if problem := decodeProblem(t, recorder.Body); problem.Code != "room_not_found" {
		t.Fatalf("code = %q, want room_not_found", problem.Code)
	}
}

func TestDayViewRefusesDateThatIsNotARealDay(t *testing.T) {
	rows := []struct {
		label string
		query string
	}{
		{label: "date absent", query: ""},
		{label: "date does not exist", query: "date=2026-02-30"},
		{label: "date in day first order", query: "date=30-11-2026"},
		{label: "date with a time", query: "date=2026-11-30T00:00"},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			rig := newRoomsRig(t)
			recorder := dayViewRecorder(rig, rig.memberToken(t), "no-such-room", row.query)
			if recorder.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want 422 without reaching the room lookup, body %s", recorder.Code, recorder.Body.String())
			}
			problem := decodeProblem(t, recorder.Body)
			if problem.Code != "validation_failed" {
				t.Fatalf("code = %q, want validation_failed", problem.Code)
			}
			if got := fieldProblemList(problem.Errors); len(got) != 1 || got[0] != "date:invalid_date" {
				t.Fatalf("errors = %v, want [date:invalid_date]", got)
			}
		})
	}
}
