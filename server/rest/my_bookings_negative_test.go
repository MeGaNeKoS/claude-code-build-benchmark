package rest

import (
	"net/http"
	"testing"
)

func TestMyBookingsRefusesBadRangeWithFieldAndCode(t *testing.T) {
	rows := []struct {
		label      string
		query      string
		wantFields []string
	}{
		{label: "from is not a real date", query: "from=2026-02-30", wantFields: []string{"from:invalid_date"}},
		{label: "to is not a date", query: "to=30-11-2026", wantFields: []string{"to:invalid_date"}},
		{label: "from present but empty", query: "from=", wantFields: []string{"from:invalid_date"}},
		{label: "from and to both bad", query: "from=x&to=y", wantFields: []string{"from:invalid_date", "to:invalid_date"}},
		{label: "to before from", query: "from=2026-12-02&to=2026-12-01", wantFields: []string{"to:before_from"}},
		{label: "range of 367 days", query: "from=2026-11-29&to=2027-12-01", wantFields: []string{"to:range_too_long"}},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			rig := newRoomsRig(t)
			recorder := myBookingsRecorder(rig, rig.memberToken(t), row.query)
			if recorder.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want 422, body %s", recorder.Code, recorder.Body.String())
			}
			problem := decodeProblem(t, recorder.Body)
			if problem.Code != "validation_failed" {
				t.Fatalf("code = %q, want validation_failed", problem.Code)
			}
			got := fieldProblemList(problem.Errors)
			if len(got) != len(row.wantFields) {
				t.Fatalf("errors = %v, want %v", got, row.wantFields)
			}
			for i := range got {
				if got[i] != row.wantFields[i] {
					t.Fatalf("errors = %v, want %v", got, row.wantFields)
				}
			}
		})
	}
}
