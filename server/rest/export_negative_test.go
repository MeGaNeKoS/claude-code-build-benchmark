package rest

import (
	"encoding/csv"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

const (
	exportNoSuchRoom     = "no-such-room"
	exportStoreCallFirst = 1
	exportStoreCallNext  = 2
	exportCutRows        = 500
	exportCutSeedRows    = 501
	exportLogStopped     = "export stream stopped"
	exportLogFailed      = "export stream failed"
	handlerPanicked      = "handler panicked"
)

func TestExportRefusesMembersAndAnonymousCallers(t *testing.T) {
	rig := newRoomsRig(t)
	member := rig.memberToken(t)
	cases := []struct {
		label      string
		token      accounts.Token
		wantStatus int
		wantCode   string
	}{
		{label: "member", token: member, wantStatus: http.StatusForbidden, wantCode: "permission_required"},
		{label: "anonymous", token: "", wantStatus: http.StatusUnauthorized, wantCode: "authorization_required"},
	}
	for _, row := range cases {
		t.Run(row.label, func(t *testing.T) {
			recorder := exportRecorder(rig, row.token, "from=2026-01-01&to=2026-01-31")
			if recorder.Code != row.wantStatus {
				t.Fatalf("status = %d, want %d; body %s", recorder.Code, row.wantStatus, recorder.Body.String())
			}
			if got := decodeProblem(t, recorder.Body).Code; got != row.wantCode {
				t.Fatalf("code = %q, want %q", got, row.wantCode)
			}
		})
	}
}

func TestExportRouteAbsentPathAnswersNotFound(t *testing.T) {
	rig := newRoomsRig(t)
	recorder := authorizedRequest(rig.handler, http.MethodGet, exportPath+"s", rig.adminToken(t), "")
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404; body %s", recorder.Code, recorder.Body.String())
	}
}

func TestExportRefusesBadRangeWithFieldAndCode(t *testing.T) {
	rig := newRoomsRig(t)
	admin := rig.adminToken(t)
	cases := []struct {
		label, query, field, code string
	}{
		{label: "missing from", query: "to=2026-01-31", field: "from", code: "required"},
		{label: "missing to", query: "from=2026-01-01", field: "to", code: "required"},
		{label: "from not a date", query: "from=2026-13-01&to=2026-01-31", field: "from", code: "invalid_date"},
		{label: "to not a date", query: "from=2026-01-01&to=2026-02-30", field: "to", code: "invalid_date"},
		{label: "to before from", query: "from=2026-01-02&to=2026-01-01", field: "to", code: "before_from"},
		{label: "more than 366 days", query: "from=2026-01-01&to=2027-01-03", field: "to", code: "range_too_long"},
	}
	for _, row := range cases {
		t.Run(row.label, func(t *testing.T) {
			recorder := exportRecorder(rig, admin, row.query)
			if recorder.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want 422; body %s", recorder.Code, recorder.Body.String())
			}
			problem := decodeProblem(t, recorder.Body)
			if problem.Code != "validation_failed" {
				t.Fatalf("code = %q, want validation_failed", problem.Code)
			}
			if got := fieldProblemList(problem.Errors); len(got) != 1 || got[0] != row.field+":"+row.code {
				t.Fatalf("errors = %v, want [%s:%s]", got, row.field, row.code)
			}
		})
	}
}

func TestExportRefusesUnknownRoomWithoutWritingCSV(t *testing.T) {
	rig := newRoomsRig(t)
	recorder := exportRecorder(rig, rig.adminToken(t), "from=2026-01-01&to=2026-01-31&room_id="+exportNoSuchRoom)
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404; body %s", recorder.Code, recorder.Body.String())
	}
	if got := recorder.Header().Get("Content-Type"); got == exportCSVContentType {
		t.Fatalf("Content-Type = %q, want a problem response", got)
	}
	if got := decodeProblem(t, recorder.Body).Code; got != "room_not_found" {
		t.Fatalf("code = %q, want room_not_found", got)
	}
}

func TestExportAnswersProblemWhenFirstPageFails(t *testing.T) {
	logs := &syncBuffer{}
	rig := newRoomsRigWith(t, rigOptions{location: roomZone, now: func() time.Time { return testStart }, logs: logs, wrapStore: exportStoreFailure(exportStoreCallFirst)})
	recorder := exportRecorder(rig, rig.adminToken(t), "from=2026-01-01&to=2026-01-31")
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500; body %s", recorder.Code, recorder.Body.String())
	}
	if got := recorder.Header().Get("Content-Disposition"); got != "" {
		t.Fatalf("Content-Disposition = %q, want none on a problem response", got)
	}
	if got := decodeProblem(t, recorder.Body).Code; got != "internal_error" {
		t.Fatalf("code = %q, want internal_error", got)
	}
}

func TestExportCutsResponseWhenLaterPageFails(t *testing.T) {
	logs := &syncBuffer{}
	rig := newRoomsRigWith(t, rigOptions{location: roomZone, now: func() time.Time { return testStart }, logs: logs, wrapStore: exportStoreFailure(exportStoreCallNext)})
	seedExportBookings(t, rig, 1, exportCutSeedRows)
	server := httptest.NewServer(rig.handler)
	t.Cleanup(server.Close)

	response := getExportWithToken(t, server.URL, rig.adminToken(t), "from=2026-06-01&to=2026-07-12")
	defer closeBody(t, response.Body)
	reader := csv.NewReader(response.Body)
	if _, err := reader.Read(); err != nil {
		t.Fatalf("read header: %v", err)
	}
	rows := 0
	var readErr error
	for readErr == nil {
		_, readErr = reader.Read()
		if readErr == nil {
			rows++
		}
	}
	if rows != exportCutRows {
		t.Fatalf("rows before cut = %d, want %d", rows, exportCutRows)
	}
	if errors.Is(readErr, io.EOF) || readErr == nil {
		t.Fatalf("read error = %v, want a cut response that is not io.EOF", readErr)
	}
	failed, found := findLogLine(t, logs, "ERROR", exportLogFailed)
	if !found {
		t.Fatalf("no error record %q; log %s", exportLogFailed, logs.String())
	}
	if failed["error"] != errExportStoreDown.Error() {
		t.Fatalf("logged error = %v, want %q", failed["error"], errExportStoreDown.Error())
	}
	if _, panicked := findLogLine(t, logs, "ERROR", handlerPanicked); panicked {
		t.Fatalf("aborting handler was logged as a panic: %s", logs.String())
	}
}

func TestExportStopsWhenClientGoneAndLogsWarning(t *testing.T) {
	logs := &syncBuffer{}
	rig := newRoomsRigWith(t, rigOptions{location: roomZone, now: func() time.Time { return testStart }, logs: logs, wrapStore: func(store booking.Store) booking.Store {
		return &clientGoneExportStore{Store: store}
	}})
	seedExportBookings(t, rig, 1, exportCutSeedRows)
	server := httptest.NewServer(rig.handler)
	t.Cleanup(server.Close)

	response := getExportWithToken(t, server.URL, rig.adminToken(t), "from=2026-06-01&to=2026-07-12")
	if _, err := csv.NewReader(response.Body).Read(); err != nil {
		t.Fatalf("read header: %v", err)
	}
	closeBody(t, response.Body)

	stopped := waitForLogLine(t, logs, "WARN", exportLogStopped)
	if stopped["error"] == nil {
		t.Fatalf("warn record has no error: %v", stopped)
	}
}
