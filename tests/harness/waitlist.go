package harness

import (
	"database/sql"
	"net/http"
	"testing"
	"time"
)

const (
	myWaitlistPath        = "/me/waitlist"
	waitlistRowsAtSQL     = `SELECT status, ended_at FROM waitlist_entries WHERE room_id = ? AND slot_start = ? ORDER BY id`
	waitlistEntryCountSQL = `SELECT COUNT(*) FROM waitlist_entries`
)

type WaitlistRow struct {
	Status  string
	EndedAt *int64
}

func WaitlistRequest(t *testing.T, token string, roomID int64, slotStart string) Request {
	t.Helper()
	return Request{Method: http.MethodPost, Path: waitlistPath, Authorization: Bearer(token), Body: bookingBody(t, roomID, slotStart)}
}

func (i *Instance) MyWaitlist(t *testing.T, token string) Response {
	t.Helper()
	return i.Do(t, Request{Method: http.MethodGet, Path: myWaitlistPath, Authorization: Bearer(token)})
}

func (i *Instance) WaitlistRowsAt(t *testing.T, roomID int64, slot time.Time) []WaitlistRow {
	t.Helper()
	database := openDatabase(t, i.DBPath)
	rows, err := database.Query(waitlistRowsAtSQL, roomID, slot.Unix())
	if err != nil {
		t.Fatalf("read waitlist rows: %v", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			t.Errorf("close waitlist rows: %v", err)
		}
	}()
	var found []WaitlistRow
	for rows.Next() {
		var row WaitlistRow
		var endedAt sql.NullInt64
		if err := rows.Scan(&row.Status, &endedAt); err != nil {
			t.Fatalf("scan waitlist row: %v", err)
		}
		if endedAt.Valid {
			row.EndedAt = &endedAt.Int64
		}
		found = append(found, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate waitlist rows: %v", err)
	}
	return found
}

func (i *Instance) WaitlistEntryCount(t *testing.T) int {
	t.Helper()
	database := openDatabase(t, i.DBPath)
	var count int
	if err := database.QueryRow(waitlistEntryCountSQL).Scan(&count); err != nil {
		t.Fatalf("count waitlist entries: %v", err)
	}
	return count
}
