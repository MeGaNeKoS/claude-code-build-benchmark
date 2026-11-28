package rest

import (
	"context"
	"database/sql"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

const (
	exportPath          = "/v1/admin/bookings/export"
	exportSeedFirstHour = "2026-06-01T00:00:00Z"
	exportSeedAccounts  = 100
	exportSeedPerAcct   = 1000
	exportSeedLimit     = 10 * time.Second
)

var exportColumns = []string{"booking_id", "room", "slot_start", "slot_end", "email", "status", "created_at", "cancelled_at"}

func exportPathWith(query string) string {
	if query == "" {
		return exportPath
	}
	return exportPath + "?" + query
}

func exportRecorder(rig roomsRig, token accounts.Token, query string) *httptest.ResponseRecorder {
	return authorizedRequest(rig.handler, http.MethodGet, exportPathWith(query), token, "")
}

func parseExportCSV(t *testing.T, body io.Reader) [][]string {
	t.Helper()
	records, err := csv.NewReader(body).ReadAll()
	if err != nil {
		t.Fatalf("read export csv: %v", err)
	}
	return records
}

func exportRowsWithoutHeader(t *testing.T, records [][]string) [][]string {
	t.Helper()
	if len(records) == 0 {
		t.Fatalf("export has no header row")
	}
	if got := records[0]; !equalStrings(got, exportColumns) {
		t.Fatalf("export header = %v, want %v", got, exportColumns)
	}
	return records[1:]
}

func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func exportStoreFailure(callNumber int) func(booking.Store) booking.Store {
	return func(store booking.Store) booking.Store {
		return &failingExportStore{Store: store, failOnCall: callNumber}
	}
}

type failingExportStore struct {
	booking.Store
	failOnCall int
	calls      int
}

var errExportStoreDown = fmt.Errorf("export store is down")

func (s *failingExportStore) ExportPage(ctx context.Context, page booking.ExportPage) ([]booking.BookingListing, error) {
	s.calls++
	if s.calls == s.failOnCall {
		return nil, errExportStoreDown
	}
	return s.Store.ExportPage(ctx, page)
}

type clientGoneExportStore struct {
	booking.Store
	calls int
}

func (s *clientGoneExportStore) ExportPage(ctx context.Context, page booking.ExportPage) ([]booking.BookingListing, error) {
	s.calls++
	if s.calls == 2 {
		select {
		case <-ctx.Done():
		case <-time.After(exportSeedLimit):
			return nil, errExportStoreDown
		}
	}
	return s.Store.ExportPage(ctx, page)
}

func waitForLogLine(t *testing.T, logs *syncBuffer, level, message string) map[string]any {
	t.Helper()
	deadline := time.Now().Add(exportSeedLimit)
	for time.Now().Before(deadline) {
		for _, line := range decodeLogLines(t, logs) {
			if line["level"] == level && line["msg"] == message {
				return line
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no %s record %q within %v; log %s", level, message, exportSeedLimit, logs.String())
	return nil
}

func findLogLine(t *testing.T, logs *syncBuffer, level, message string) (map[string]any, bool) {
	t.Helper()
	for _, line := range decodeLogLines(t, logs) {
		if line["level"] == level && line["msg"] == message {
			return line, true
		}
	}
	return nil, false
}

func seedExportBookings(t *testing.T, rig roomsRig, accountCount, perAccount int) {
	t.Helper()
	first, err := time.Parse(time.RFC3339, exportSeedFirstHour)
	if err != nil {
		t.Fatalf("parse seed start: %v", err)
	}
	tx, err := rig.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatalf("begin seed transaction: %v", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()
	seedRoom(t, tx, first)
	for account := range accountCount {
		seedAccount(t, tx, account, first)
	}
	insertBooking := prepareStatement(t, tx, `INSERT INTO bookings (id, room_id, account_id, start_at, state, created_at, cancelled_at) VALUES (?, ?, ?, ?, 'confirmed', ?, NULL)`)
	defer closeStatement(t, insertBooking)
	for account := range accountCount {
		for hour := range perAccount {
			start := first.Add(time.Duration(hour) * time.Hour)
			id := fmt.Sprintf("seed-booking-%d-%d", account, hour)
			if _, err := insertBooking.Exec(id, "seed-room", seedAccountID(account), start.Unix(), first.Unix()); err != nil {
				t.Fatalf("insert seed booking %s: %v", id, err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit seed transaction: %v", err)
	}
}

func seedRoom(t *testing.T, tx *sql.Tx, created time.Time) {
	t.Helper()
	if _, err := tx.Exec(`INSERT INTO rooms (id, name, name_key, capacity, opening_hours, created_at) VALUES ('seed-room', 'Seed', 'seed', 500, '{}', ?)`, created.Unix()); err != nil {
		t.Fatalf("insert seed room: %v", err)
	}
}

func seedAccount(t *testing.T, tx *sql.Tx, account int, created time.Time) {
	t.Helper()
	email := fmt.Sprintf("seed-%03d@example.com", account)
	if _, err := tx.Exec(`INSERT INTO accounts (id, email, role, password_hash, created_at) VALUES (?, ?, 'member', 'unused', ?)`, seedAccountID(account), email, created.Unix()); err != nil {
		t.Fatalf("insert seed account %s: %v", email, err)
	}
}

func seedAccountID(account int) string {
	return fmt.Sprintf("seed-account-%03d", account)
}

func prepareStatement(t *testing.T, tx *sql.Tx, query string) *sql.Stmt {
	t.Helper()
	statement, err := tx.PrepareContext(context.Background(), query)
	if err != nil {
		t.Fatalf("prepare %q: %v", query, err)
	}
	return statement
}

func closeStatement(t *testing.T, statement *sql.Stmt) {
	t.Helper()
	if err := statement.Close(); err != nil {
		t.Errorf("close statement: %v", err)
	}
}

func getExportWithToken(t *testing.T, baseURL string, token accounts.Token, query string) *http.Response {
	t.Helper()
	request, err := http.NewRequest(http.MethodGet, baseURL+exportPathWith(query), nil)
	if err != nil {
		t.Fatalf("build export request: %v", err)
	}
	request.Header.Set("Authorization", bearer(token))
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("export request: %v", err)
	}
	return response
}
