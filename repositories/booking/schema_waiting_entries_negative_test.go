package booking

import (
	"strings"
	"testing"
)

func TestSchemaRefusesInvalidWaitingEntryRows(t *testing.T) {
	rows := []struct {
		label     string
		insert    waitingEntryFixture
		wantError string
	}{
		{
			label:     "second waiting entry for the same account, room, and start",
			insert:    waitingEntryFixture{id: "entry-2", roomID: "room-1", accountID: "account-a", state: "waiting", startSeconds: 36000, joinedSeconds: 32000},
			wantError: "UNIQUE constraint failed",
		},
		{
			label:     "state outside waiting, promoted, withdrawn, dropped, and expired",
			insert:    waitingEntryFixture{id: "entry-2", roomID: "room-2", accountID: "account-a", state: "pending", startSeconds: 36000, joinedSeconds: 32000},
			wantError: "CHECK constraint failed",
		},
		{
			label:     "room that does not exist",
			insert:    waitingEntryFixture{id: "entry-2", roomID: "room-9", accountID: "account-a", state: "waiting", startSeconds: 36000, joinedSeconds: 32000},
			wantError: "FOREIGN KEY constraint failed",
		},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			fixture := openTestStore(t)
			seedSchemaRows(t, fixture.db)
			mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
				id: "entry-1", roomID: "room-1", accountID: "account-a", state: "waiting", startSeconds: 36000, joinedSeconds: 31000,
			})
			err := insertWaitingEntryRow(fixture.db, row.insert)
			if err == nil {
				t.Fatal("insert succeeded, want the schema to refuse the row")
			}
			if !strings.Contains(err.Error(), row.wantError) {
				t.Fatalf("insert error = %v, want it to contain %q", err, row.wantError)
			}
		})
	}
}
