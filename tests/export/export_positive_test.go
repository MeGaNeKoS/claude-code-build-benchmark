package export

import (
	"mime"
	"net/http"
	"reflect"
	"strconv"
	"testing"
	"time"

	"roombooking/tests/testapp"
)

const (
	dayBeforeFrom  = "2026-01-02T00:00:00Z"
	firstOpenFrom  = "2026-01-02T22:00:00Z"
	cancelledInDay = "2026-01-04T02:00:00Z"
	lastOpenTo     = "2026-01-05T07:00:00Z"
	dayAfterTo     = "2026-01-05T22:00:00Z"
	dayStart       = "2026-01-02T10:00:00Z"
	dayLater       = "2026-01-02T11:00:00Z"
	createdLocal   = "2026-01-01T19:00:00+10:00"
	localOffsetSec = 10 * 60 * 60
)

func TestExportWritesTheRangeInOrderWithEveryCell(t *testing.T) {
	t.Parallel()
	zone := time.FixedZone("UTC+10", localOffsetSec)
	_, baseURL, admin := startExport(t, testapp.Options{Location: zone})
	roomID := createRoom(t, baseURL, admin, "Front", 5)
	before := testapp.MemberToken(t, baseURL, "before@example.com")
	bookingOf(t, baseURL, before, roomID, dayBeforeFrom)
	first := testapp.MemberToken(t, baseURL, "first@example.com")
	firstID := bookingOf(t, baseURL, first, roomID, firstOpenFrom)
	second := testapp.MemberToken(t, baseURL, "second@example.com")
	cancelledID := bookingOf(t, baseURL, second, roomID, cancelledInDay)
	cancelBooking(t, baseURL, second, cancelledID)
	last := testapp.MemberToken(t, baseURL, "last@example.com")
	lastID := bookingOf(t, baseURL, last, roomID, lastOpenTo)
	after := testapp.MemberToken(t, baseURL, "after@example.com")
	bookingOf(t, baseURL, after, roomID, dayAfterTo)

	got := getExport(t, baseURL, admin, exportQuery("2026-01-03", "2026-01-05"))

	if got.status != http.StatusOK {
		t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}
	if contentType := got.header.Get("Content-Type"); contentType != "text/csv; charset=utf-8" {
		t.Errorf("Content-Type = %q, want text/csv; charset=utf-8", contentType)
	}
	disposition, parameters, err := mime.ParseMediaType(got.header.Get("Content-Disposition"))
	if err != nil {
		t.Fatalf("parse Content-Disposition %q: %v", got.header.Get("Content-Disposition"), err)
	}
	if disposition != "attachment" || parameters["filename"] != "bookings-2026-01-03-2026-01-05.csv" {
		t.Errorf("Content-Disposition = %q %v, want attachment with filename bookings-2026-01-03-2026-01-05.csv", disposition, parameters)
	}
	want := [][]string{
		{"booking_id", "room", "slot_start", "slot_end", "email", "status", "created_at", "cancelled_at"},
		{strconv.FormatInt(firstID, 10), "Front", "2026-01-03T08:00:00+10:00", "2026-01-03T09:00:00+10:00", "first@example.com", "confirmed", createdLocal, ""},
		{strconv.FormatInt(cancelledID, 10), "Front", "2026-01-04T12:00:00+10:00", "2026-01-04T13:00:00+10:00", "second@example.com", "cancelled", createdLocal, createdLocal},
		{strconv.FormatInt(lastID, 10), "Front", "2026-01-05T17:00:00+10:00", "2026-01-05T18:00:00+10:00", "last@example.com", "confirmed", createdLocal, ""},
	}
	if rows := readRows(t, got.body); !reflect.DeepEqual(rows, want) {
		t.Errorf("rows = %v\nwant %v", rows, want)
	}
}

func TestExportLeavesOutWaitlistEntries(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startExport(t, testapp.Options{})
	roomID := createRoom(t, baseURL, admin, "Single", 1)
	holder := testapp.MemberToken(t, baseURL, "holder@example.com")
	bookingOf(t, baseURL, holder, roomID, dayStart)
	waiter := testapp.MemberToken(t, baseURL, "waiter@example.com")
	joinWaitlist(t, baseURL, waiter, roomID, dayStart)

	got := getExport(t, baseURL, admin, exportQuery("2026-01-02", "2026-01-02"))

	rows := readRows(t, got.body)
	if len(rows) != 2 || rows[1][4] != "holder@example.com" {
		t.Errorf("rows = %v, want the header and the holder's booking only", rows)
	}
}

func TestExportFiltersByRoomAndKeepsADeletedRoomsName(t *testing.T) {
	t.Parallel()
	program, baseURL, admin := startExport(t, testapp.Options{})
	front := createRoom(t, baseURL, admin, "Front", 2)
	back := createRoom(t, baseURL, admin, "Back", 2)
	frontUser := testapp.MemberToken(t, baseURL, "front@example.com")
	bookingOf(t, baseURL, frontUser, front, dayStart)
	backUser := testapp.MemberToken(t, baseURL, "back@example.com")
	bookingOf(t, baseURL, backUser, back, dayStart)
	frontOnly := exportQuery("2026-01-02", "2026-01-02") + "&" + roomIDField + "=" + strconv.FormatInt(front, 10)

	if rows := readRows(t, getExport(t, baseURL, admin, frontOnly).body); len(rows) != 2 || rows[1][1] != "Front" {
		t.Errorf("filtered rows = %v, want the header and one Front row", rows)
	}

	program.Clock.Set(time.Date(2026, time.January, 3, 9, 0, 0, 0, time.UTC))
	lateAdmin := testapp.AdminToken(t, baseURL)
	deleteRoom(t, baseURL, lateAdmin, front)

	got := getExport(t, baseURL, lateAdmin, frontOnly)
	if got.status != http.StatusOK {
		t.Fatalf("export of a deleted room: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}
	rows := readRows(t, got.body)
	if len(rows) != 2 || rows[1][1] != "Front" || rows[1][4] != "front@example.com" {
		t.Errorf("deleted room rows = %v, want the header and the Front row", rows)
	}
}

func TestExportNeutralizesRiskyCellsAndReadsQuotedTextBack(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startExport(t, testapp.Options{})
	formulaRoom := createRoom(t, baseURL, admin, `=HYPERLINK("x")`, 1)
	quotedRoom := createRoom(t, baseURL, admin, "a, \"b\"\nc", 1)
	plus := testapp.MemberToken(t, baseURL, "+1@example.com")
	bookingOf(t, baseURL, plus, formulaRoom, dayStart)
	plain := testapp.MemberToken(t, baseURL, "plain@example.com")
	bookingOf(t, baseURL, plain, quotedRoom, dayLater)

	rows := readRows(t, getExport(t, baseURL, admin, exportQuery("2026-01-02", "2026-01-02")).body)

	if len(rows) != 3 {
		t.Fatalf("rows = %v, want the header and two bookings", rows)
	}
	if rows[1][1] != `'=HYPERLINK("x")` || rows[1][4] != "'+1@example.com" {
		t.Errorf("formula cells = %q and %q, want quote-prefixed", rows[1][1], rows[1][4])
	}
	if rows[2][1] != "a, \"b\"\nc" || rows[2][4] != "plain@example.com" {
		t.Errorf("quoted cells = %q and %q, want unchanged", rows[2][1], rows[2][4])
	}
}

func TestExportOfAnEmptyRangeIsTheHeaderRow(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startExport(t, testapp.Options{})
	createRoom(t, baseURL, admin, "Quiet", 1)

	got := getExport(t, baseURL, admin, exportQuery("2026-01-05", "2026-01-06"))

	if got.status != http.StatusOK {
		t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}
	if rows := readRows(t, got.body); !reflect.DeepEqual(rows, [][]string{{"booking_id", "room", "slot_start", "slot_end", "email", "status", "created_at", "cancelled_at"}}) {
		t.Errorf("rows = %v, want the header row alone", rows)
	}
}

func TestExportAcceptsARangeOf366DaysApart(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startExport(t, testapp.Options{})

	got := getExport(t, baseURL, admin, exportQuery("2026-01-01", "2027-01-02"))

	if got.status != http.StatusOK {
		t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}
	if rows := readRows(t, got.body); len(rows) != 1 {
		t.Errorf("rows = %v, want the header row alone", rows)
	}
}
