package export_test

import (
	"net/http"
	"net/url"
	"testing"

	"roombooking/tests/harness"
)

const (
	anonymousPrincipal = "anonymous"
	adminPrincipal     = "admin"
	memberPrincipal    = "member"
	memberEmail        = "member@example.test"
	fallBackStartDate  = "2027-01-01"
	fallBackEndDate    = "2028-01-02"
	backwardsFrom      = "2028-02-05"
	backwardsTo        = "2027-01-01"
)

type refusalRow struct {
	name      string
	principal string
	query     url.Values
	status    int
	code      string
	field     string
}

func principalToken(t *testing.T, instance *harness.Instance, principal string) string {
	t.Helper()
	switch principal {
	case adminPrincipal:
		return instance.AdminToken(t)
	case memberPrincipal:
		return signedInMember(t, instance, memberEmail)
	case anonymousPrincipal:
		return ""
	}
	t.Fatalf("unknown principal %q", principal)
	return ""
}

func exportAs(t *testing.T, instance *harness.Instance, principal string, query url.Values) harness.Response {
	t.Helper()
	token := principalToken(t, instance, principal)
	if principal == anonymousPrincipal {
		return instance.Do(t, harness.Request{Method: http.MethodGet, Path: "/admin/exports/bookings.csv?" + query.Encode()})
	}
	return instance.ExportBookings(t, token, query)
}

func requireRefusal(t *testing.T, response harness.Response, row refusalRow) {
	t.Helper()
	if row.field == "" {
		response.RequireProblem(t, row.status, row.code)
		return
	}
	problem := response.RequireFieldProblem(t, row.status, row.code)
	if got := problem.Errors[0].Field; got != row.field {
		t.Fatalf("first field error %q, want %q", got, row.field)
	}
}

func TestRangeOfMoreThan366DaysIsRefused(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	response := exportAs(t, instance, adminPrincipal, rangeQuery(fallBackStartDate, fallBackEndDate))
	response.RequireProblem(t, http.StatusUnprocessableEntity, rangeTooLongCode)
}

func TestExportRefusals(t *testing.T) {
	refusals := []refusalRow{
		{name: "from missing", principal: adminPrincipal, query: url.Values{"to": {tuesdayDate}}, status: http.StatusBadRequest, code: invalidFieldCode, field: "from"},
		{name: "from is not a real date", principal: adminPrincipal, query: rangeQuery("2027-02-30", tuesdayDate), status: http.StatusBadRequest, code: invalidFieldCode, field: "from"},
		{name: "from is not zero padded", principal: adminPrincipal, query: rangeQuery("2027-1-5", tuesdayDate), status: http.StatusBadRequest, code: invalidFieldCode, field: "from"},
		{name: "to missing", principal: adminPrincipal, query: url.Values{"from": {tuesdayDate}}, status: http.StatusBadRequest, code: invalidFieldCode, field: "to"},
		{name: "to is not a date", principal: adminPrincipal, query: rangeQuery(tuesdayDate, "x"), status: http.StatusBadRequest, code: invalidFieldCode, field: "to"},
		{name: "room_id is not an integer", principal: adminPrincipal, query: withRoom(rangeQuery(tuesdayDate, tuesdayDate), "abc"), status: http.StatusBadRequest, code: invalidFieldCode, field: "room_id"},
		{name: "room_id never used", principal: adminPrincipal, query: withRoom(rangeQuery(tuesdayDate, tuesdayDate), "999"), status: http.StatusNotFound, code: roomNotFoundCode},
		{name: "room_id zero", principal: adminPrincipal, query: withRoom(rangeQuery(tuesdayDate, tuesdayDate), "0"), status: http.StatusNotFound, code: roomNotFoundCode},
		{name: "room_id minus one", principal: adminPrincipal, query: withRoom(rangeQuery(tuesdayDate, tuesdayDate), "-1"), status: http.StatusNotFound, code: roomNotFoundCode},
		{name: "from after to", principal: adminPrincipal, query: rangeQuery("2027-01-06", tuesdayDate), status: http.StatusBadRequest, code: invalidFieldCode, field: "to"},
		{name: "member is forbidden", principal: memberPrincipal, query: rangeQuery(tuesdayDate, tuesdayDate), status: http.StatusForbidden, code: forbiddenCode},
		{name: "no token is unauthenticated", principal: anonymousPrincipal, query: rangeQuery(tuesdayDate, tuesdayDate), status: http.StatusUnauthorized, code: unauthenticatedCode},
	}
	for _, row := range refusals {
		t.Run(row.name, func(t *testing.T) {
			instance := harness.Start(t, harness.Options{})
			requireRefusal(t, exportAs(t, instance, row.principal, row.query), row)
		})
	}
}

func TestExportRejectsOtherMethodsWithAllowHeader(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	response := instance.Do(t, harness.Request{Method: http.MethodPost, Path: "/admin/exports/bookings.csv?" + rangeQuery(tuesdayDate, tuesdayDate).Encode(), Authorization: harness.Bearer(admin)})
	response.RequireStatus(t, http.StatusMethodNotAllowed)
	if got := response.Header.Get("Allow"); got != exportAllowHeader {
		t.Fatalf("Allow %q, want %q", got, exportAllowHeader)
	}
}

func TestExportChecksRunInTheirOrder(t *testing.T) {
	orderRows := []refusalRow{
		{name: "member with a bad from gets the date error", principal: memberPrincipal, query: rangeQuery("2027-02-30", tuesdayDate), status: http.StatusBadRequest, code: invalidFieldCode, field: "from"},
		{name: "member with a bad room_id gets the room_id error", principal: memberPrincipal, query: withRoom(rangeQuery(tuesdayDate, tuesdayDate), "abc"), status: http.StatusBadRequest, code: invalidFieldCode, field: "room_id"},
		{name: "member with from after to is forbidden", principal: memberPrincipal, query: rangeQuery("2027-01-06", tuesdayDate), status: http.StatusForbidden, code: forbiddenCode},
		{name: "admin with from after to 400 days apart gets the to error", principal: adminPrincipal, query: rangeQuery(backwardsFrom, backwardsTo), status: http.StatusBadRequest, code: invalidFieldCode, field: "to"},
		{name: "367 days with an unknown room gets the range error", principal: adminPrincipal, query: withRoom(rangeQuery(fallBackStartDate, fallBackEndDate), "999"), status: http.StatusUnprocessableEntity, code: rangeTooLongCode},
	}
	for _, row := range orderRows {
		t.Run(row.name, func(t *testing.T) {
			instance := harness.Start(t, harness.Options{})
			requireRefusal(t, exportAs(t, instance, row.principal, row.query), row)
		})
	}
}

func withRoom(query url.Values, roomID string) url.Values {
	query.Set("room_id", roomID)
	return query
}
