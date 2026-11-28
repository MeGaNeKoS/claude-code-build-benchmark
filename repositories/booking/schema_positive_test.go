package booking

import (
	"database/sql"
	"testing"
)

func TestLiveNameKeyIsReusableAfterSoftDelete(t *testing.T) {
	testStore := openTestStore(t)
	deleted := roomRow{id: "room-1", name: "Meeting", nameKey: "meeting", capacity: 4,
		deletedAt: sql.NullInt64{Int64: 100, Valid: true}}
	if err := insertRoomRow(testStore.db, deleted); err != nil {
		t.Fatalf("insert deleted room: %v", err)
	}
	live := roomRow{id: "room-2", name: "Meeting", nameKey: "meeting", capacity: 4}
	if err := insertRoomRow(testStore.db, live); err != nil {
		t.Fatalf("insert live room with the same name key: %v", err)
	}
}
