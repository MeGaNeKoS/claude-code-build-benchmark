package booking

import (
	"database/sql"
	"testing"
)

func TestSchemaAcceptsWaitingEntryAfterWithdrawnOneForSameSlot(t *testing.T) {
	fixture := openTestStore(t)
	seedSchemaRows(t, fixture.db)
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-1", roomID: "room-1", accountID: "account-a", state: "withdrawn",
		startSeconds: 36000, joinedSeconds: 30000, endedSeconds: sql.NullInt64{Int64: 31000, Valid: true},
	})
	mustInsertWaitingEntry(t, fixture.db, waitingEntryFixture{
		id: "entry-2", roomID: "room-1", accountID: "account-a", state: "waiting",
		startSeconds: 36000, joinedSeconds: 32000,
	})
}
