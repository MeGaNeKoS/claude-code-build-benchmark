package booking

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

type waitingEntryFixture struct {
	id, roomID, accountID, state string
	startSeconds, joinedSeconds  int64
	endedSeconds                 sql.NullInt64
}

func insertWaitingEntryRow(db *sql.DB, row waitingEntryFixture) error {
	_, err := db.ExecContext(context.Background(),
		`INSERT INTO waiting_entries (id, room_id, account_id, start_at, joined_at, ended_at, state)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		row.id, row.roomID, row.accountID, row.startSeconds, row.joinedSeconds, row.endedSeconds, row.state)
	return err
}

func mustInsertWaitingEntry(t *testing.T, db *sql.DB, row waitingEntryFixture) {
	t.Helper()
	if err := insertWaitingEntryRow(db, row); err != nil {
		t.Fatalf("insert waiting entry %s: %v", row.id, err)
	}
}

func storedEntryCount(t *testing.T, db *sql.DB, query string, args ...any) int {
	t.Helper()
	var count int
	if err := db.QueryRowContext(context.Background(), query, args...).Scan(&count); err != nil {
		t.Fatalf("count waiting entries: %v", err)
	}
	return count
}

func waitingEntryFor(id string, room booking.RoomID, account accounts.AccountID, start time.Time) booking.WaitingEntry {
	return booking.WaitingEntry{
		ID:       booking.EntryID(id),
		Account:  account,
		RoomID:   room,
		Start:    start,
		State:    booking.EntryWaiting,
		JoinedAt: bookingTestNow(),
	}
}

func assertSameEntry(t *testing.T, got, want booking.WaitingEntry) {
	t.Helper()
	if got.ID != want.ID || got.Account != want.Account || got.RoomID != want.RoomID || got.State != want.State {
		t.Fatalf("entry = %+v, want %+v", got, want)
	}
	if !got.Start.Equal(want.Start) || !got.JoinedAt.Equal(want.JoinedAt) || !got.EndedAt.Equal(want.EndedAt) {
		t.Fatalf("entry instants = %+v, want %+v", got, want)
	}
}

func assertListedEntries(t *testing.T, got, want []booking.EntryListing) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("listed %d entries, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		assertSameEntry(t, got[i].Entry, want[i].Entry)
		if got[i].RoomName != want[i].RoomName {
			t.Fatalf("listing %d room name = %q, want %q", i, got[i].RoomName, want[i].RoomName)
		}
	}
}
