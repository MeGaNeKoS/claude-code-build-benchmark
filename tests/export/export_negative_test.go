package export

import (
	"net/http"
	"slices"
	"testing"

	"roombooking/tests/testapp"
)

type refusal struct {
	name       string
	caller     string
	query      string
	wantStatus int
	wantCode   string
	wantField  string
}

func TestExportRefusals(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startExport(t, testapp.Options{})
	member := testapp.MemberToken(t, baseURL, "member@example.com")
	tokens := map[string]string{"admin": admin, "member": member, "none": ""}
	const validRange = "from=2026-01-03&to=2026-01-05"
	refusals := []refusal{
		{name: "member", caller: "member", query: validRange, wantStatus: http.StatusForbidden, wantCode: adminOnlyCode},
		{name: "no token", caller: "none", query: validRange, wantStatus: http.StatusUnauthorized, wantCode: authRequiredCode},
		{name: "from missing", caller: "admin", query: "to=2026-01-05", wantStatus: http.StatusUnprocessableEntity, wantCode: validationCode, wantField: "from"},
		{name: "to missing", caller: "admin", query: "from=2026-01-03", wantStatus: http.StatusUnprocessableEntity, wantCode: validationCode, wantField: "to"},
		{name: "from not a calendar date", caller: "admin", query: "from=2026-02-30&to=2026-03-01", wantStatus: http.StatusUnprocessableEntity, wantCode: validationCode, wantField: "from"},
		{name: "to not a calendar date", caller: "admin", query: "from=2026-01-03&to=2026-13-01", wantStatus: http.StatusUnprocessableEntity, wantCode: validationCode, wantField: "to"},
		{name: "to before from", caller: "admin", query: "from=2026-01-05&to=2026-01-03", wantStatus: http.StatusUnprocessableEntity, wantCode: validationCode, wantField: "to"},
		{name: "367 days apart", caller: "admin", query: "from=2026-01-01&to=2027-01-03", wantStatus: http.StatusUnprocessableEntity, wantCode: validationCode, wantField: "to"},
		{name: "room_id not a number", caller: "admin", query: validRange + "&room_id=abc", wantStatus: http.StatusNotFound, wantCode: roomNotFoundCode},
		{name: "room_id zero", caller: "admin", query: validRange + "&room_id=0", wantStatus: http.StatusNotFound, wantCode: roomNotFoundCode},
		{name: "room_id negative", caller: "admin", query: validRange + "&room_id=-1", wantStatus: http.StatusNotFound, wantCode: roomNotFoundCode},
		{name: "room_id names no room", caller: "admin", query: validRange + "&room_id=999", wantStatus: http.StatusNotFound, wantCode: roomNotFoundCode},
	}
	for _, tc := range refusals {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := getExport(t, baseURL, tokens[tc.caller], tc.query)
			if got.status != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body %s", got.status, tc.wantStatus, got.body)
			}
			problem := decodeProblem(t, got)
			if problem.Code != tc.wantCode {
				t.Errorf("code = %q, want %q", problem.Code, tc.wantCode)
			}
			if tc.wantField != "" && !hasField(problem, tc.wantField) {
				t.Errorf("errors = %v, want a field error on %q", problem.Errors, tc.wantField)
			}
		})
	}
}

func hasField(problem problemReply, field string) bool {
	return slices.ContainsFunc(problem.Errors, func(entry fieldError) bool {
		return entry.Field == field
	})
}
