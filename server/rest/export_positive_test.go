package rest

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
	"time"
)

const (
	exportCSVContentType   = "text/csv; charset=utf-8"
	exportSampleRows       = 10000
	exportPeakHeapBound    = 16 << 20
	exportHeaderFilename   = "bookings_2026-01-01_2026-01-31.csv"
	exportCreatedAtTestRow = "2026-11-29T14:00:00+02:00"
)

func TestAdminExportAnswersCSVWithAttachmentName(t *testing.T) {
	rig := newRoomsRig(t)
	recorder := exportRecorder(rig, rig.adminToken(t), "from=2026-01-01&to=2026-01-31")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	if got := recorder.Header().Get("Content-Type"); got != exportCSVContentType {
		t.Fatalf("Content-Type = %q, want %q", got, exportCSVContentType)
	}
	disposition := recorder.Header().Get("Content-Disposition")
	if want := `attachment; filename="` + exportHeaderFilename + `"`; disposition != want {
		t.Fatalf("Content-Disposition = %q, want %q", disposition, want)
	}
	_, params, err := mime.ParseMediaType(disposition)
	if err != nil {
		t.Fatalf("parse Content-Disposition: %v", err)
	}
	if params["filename"] != exportHeaderFilename {
		t.Fatalf("filename = %q, want %q", params["filename"], exportHeaderFilename)
	}
}

func TestExportListsInRangeBookingsInServiceOrder(t *testing.T) {
	rig := newRoomsRig(t)
	admin := rig.adminToken(t)
	meeting := createdRoomID(t, rig, admin, "Meeting", 2, roomHoursEveryDay)
	lab := createdRoomID(t, rig, admin, "Lab", 2, roomHoursEveryDay)
	full := createdRoomID(t, rig, admin, "Full", 1, roomHoursEveryDay)
	ann := rig.memberToken(t)
	ben := memberWithEmail(t, rig, secondMemberEmail)
	cam := memberWithEmail(t, rig, thirdMemberEmail)

	first := mustBook(t, rig, ann, meeting, "2026-11-30T10:00:00+02:00")
	cancelled := mustBook(t, rig, ben, meeting, "2026-12-02T12:00:00+02:00")
	if recorder := cancelRecorder(rig.handler, ben, cancelled["id"].(string)); recorder.Code != http.StatusOK {
		t.Fatalf("cancel status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	seat := mustBook(t, rig, ann, full, "2026-12-03T13:00:00+02:00")
	mustJoinWaitlist(t, rig, cam, full, "2026-12-03T13:00:00+02:00")
	last := mustBook(t, rig, ben, lab, "2026-12-06T16:00:00+02:00")
	mustBook(t, rig, ann, meeting, "2026-12-07T09:00:00+02:00")

	records := parseExportCSV(t, exportRecorder(rig, admin, "from=2026-11-30&to=2026-12-06").Body)
	got := exportRowsWithoutHeader(t, records)
	want := [][]string{
		{first["id"].(string), "Meeting", "2026-11-30T10:00:00+02:00", "2026-11-30T11:00:00+02:00", "ann@example.com", "confirmed", exportCreatedAtTestRow, ""},
		{cancelled["id"].(string), "Meeting", "2026-12-02T12:00:00+02:00", "2026-12-02T13:00:00+02:00", "ben@example.com", "cancelled", exportCreatedAtTestRow, exportCreatedAtTestRow},
		{seat["id"].(string), "Full", "2026-12-03T13:00:00+02:00", "2026-12-03T14:00:00+02:00", "ann@example.com", "confirmed", exportCreatedAtTestRow, ""},
		{last["id"].(string), "Lab", "2026-12-06T16:00:00+02:00", "2026-12-06T17:00:00+02:00", "ben@example.com", "confirmed", exportCreatedAtTestRow, ""},
	}
	assertExportRows(t, got, want)
}

func assertExportRows(t *testing.T, got, want [][]string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("export has %d rows, want %d: %v", len(got), len(want), got)
	}
	for index := range want {
		if !equalStrings(got[index], want[index]) {
			t.Fatalf("row %d = %v, want %v", index, got[index], want[index])
		}
	}
}

func TestExportFiltersByRoomIncludingDeletedRoom(t *testing.T) {
	clock := testStart
	rig := newRoomsRigAt(t, roomZone, func() time.Time { return clock })
	admin := rig.adminToken(t)
	retired := createdRoomID(t, rig, admin, "Retired", 2, roomHoursEveryDay)
	kept := createdRoomID(t, rig, admin, "Kept", 2, roomHoursEveryDay)
	ann := rig.memberToken(t)
	retiredBooking := mustBook(t, rig, ann, retired, "2026-11-30T10:00:00+02:00")
	mustBook(t, rig, ann, kept, "2026-11-30T11:00:00+02:00")
	clock = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	if recorder := deleteRoomRecorder(rig, admin, retired); recorder.Code != http.StatusNoContent {
		t.Fatalf("delete room status = %d, body %s", recorder.Code, recorder.Body.String())
	}

	query := "from=2026-11-30&to=2026-11-30&room_id=" + retired
	got := exportRowsWithoutHeader(t, parseExportCSV(t, exportRecorder(rig, admin, query).Body))
	want := [][]string{
		{retiredBooking["id"].(string), "Retired", "2026-11-30T10:00:00+02:00", "2026-11-30T11:00:00+02:00", "ann@example.com", "confirmed", exportCreatedAtTestRow, ""},
	}
	assertExportRows(t, got, want)
}

func TestExportGuardsFormulaCellsAndReadsQuotedCellsBack(t *testing.T) {
	rig := newRoomsRig(t)
	admin := rig.adminToken(t)
	formulaRoom := createdRoomID(t, rig, admin, "=SUM(A1)", 4, roomHoursEveryDay)
	quotedRoom := createdRoomID(t, rig, admin, "Board, \"A\"\nB", 2, roomHoursEveryDay)

	wantCells := map[string][2]string{}
	for index, email := range []string{"+plus@example.com", "-minus@example.com", "=equal@example.com"} {
		member := memberWithEmail(t, rig, email)
		start := fmt.Sprintf("2026-11-30T%02d:00:00+02:00", 10+index)
		booking := mustBook(t, rig, member, formulaRoom, start)
		wantCells[booking["id"].(string)] = [2]string{"'=SUM(A1)", "'" + email}
	}
	quoted := mustBook(t, rig, admin, quotedRoom, "2026-11-30T15:00:00+02:00")
	wantCells[quoted["id"].(string)] = [2]string{"Board, \"A\"\nB", "admin@example.com"}

	records := exportRowsWithoutHeader(t, parseExportCSV(t, exportRecorder(rig, admin, "from=2026-11-30&to=2026-11-30").Body))
	if len(records) != len(wantCells) {
		t.Fatalf("export has %d rows, want %d", len(records), len(wantCells))
	}
	for _, row := range records {
		want, ok := wantCells[row[0]]
		if !ok {
			t.Fatalf("unexpected row %v", row)
		}
		if row[1] != want[0] || row[4] != want[1] {
			t.Fatalf("row %v: room and email = %q, %q; want %q, %q", row, row[1], row[4], want[0], want[1])
		}
	}
}

func TestGuardCellPrefixesOnlyFormulaLeaders(t *testing.T) {
	cases := []struct {
		label, value, want string
	}{
		{label: "equals", value: "=SUM(A1)", want: "'=SUM(A1)"},
		{label: "plus", value: "+1", want: "'+1"},
		{label: "minus", value: "-1", want: "'-1"},
		{label: "at", value: "@cmd", want: "'@cmd"},
		{label: "tab", value: "\tx", want: "'\tx"},
		{label: "carriage return", value: "\rx", want: "'\rx"},
		{label: "plain", value: "Meeting", want: "Meeting"},
		{label: "empty", value: "", want: ""},
		{label: "comma and quote", value: "Board, \"A\"", want: "Board, \"A\""},
		{label: "newline inside", value: "A\nB", want: "A\nB"},
	}
	for _, row := range cases {
		t.Run(row.label, func(t *testing.T) {
			if got := guardCell(row.value); got != row.want {
				t.Fatalf("guardCell(%q) = %q, want %q", row.value, got, row.want)
			}
		})
	}
}

func TestExportWritesLocalRFC3339AcrossTheOctoberFold(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatalf("LoadLocation: %v", err)
	}
	clock := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
	rig := newRoomsRigAt(t, berlin, func() time.Time { return clock })
	admin := rig.adminToken(t)
	room := createdRoomID(t, rig, admin, "Meeting", 2, roomHoursEveryDay)
	ann := rig.memberToken(t)
	mustBook(t, rig, ann, room, "2026-10-25T02:00:00+02:00")
	mustBook(t, rig, ann, room, "2026-10-25T02:00:00+01:00")

	records := exportRowsWithoutHeader(t, parseExportCSV(t, exportRecorder(rig, admin, "from=2026-10-25&to=2026-10-25").Body))
	if len(records) != 2 {
		t.Fatalf("export has %d rows, want 2", len(records))
	}
	wantSlots := [][2]string{
		{"2026-10-25T02:00:00+02:00", "2026-10-25T02:00:00+01:00"},
		{"2026-10-25T02:00:00+01:00", "2026-10-25T03:00:00+01:00"},
	}
	for index, row := range records {
		if row[2] != wantSlots[index][0] || row[3] != wantSlots[index][1] {
			t.Fatalf("row %d slots = %q, %q; want %q, %q", index, row[2], row[3], wantSlots[index][0], wantSlots[index][1])
		}
		if row[7] != "" {
			t.Fatalf("row %d cancelled_at = %q, want empty for a confirmed booking", index, row[7])
		}
	}
}

func TestExportStreamsHundredThousandRowsWithoutBuffering(t *testing.T) {
	rig := newRoomsRig(t)
	seedExportBookings(t, rig, exportSeedAccounts, exportSeedPerAcct)
	server := httptest.NewServer(rig.handler)
	t.Cleanup(server.Close)

	baseline := heapInUseAfterGC()
	peak := baseline
	response := getExportWithToken(t, server.URL, rig.adminToken(t), "from=2026-06-01&to=2026-07-12")
	defer closeBody(t, response.Body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", response.StatusCode)
	}
	reader := csv.NewReader(response.Body)
	reader.ReuseRecord = true
	if _, err := reader.Read(); err != nil {
		t.Fatalf("read header: %v", err)
	}
	rows := 0
	for {
		_, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("read row %d: %v", rows+1, err)
		}
		rows++
		if rows%exportSampleRows == 0 {
			peak = max(peak, heapInUseAfterGC())
		}
	}
	if want := exportSeedAccounts * exportSeedPerAcct; rows != want {
		t.Fatalf("export rows = %d, want %d", rows, want)
	}
	if growth := peak - baseline; growth >= exportPeakHeapBound {
		t.Fatalf("heap grew by %d bytes during export, bound %d", growth, exportPeakHeapBound)
	}
}

func heapInUseAfterGC() uint64 {
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return stats.HeapAlloc
}
