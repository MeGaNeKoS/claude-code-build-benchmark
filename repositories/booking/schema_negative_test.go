package booking

import (
	"strings"
	"testing"
)

func TestSchemaRefusesInvalidRoomRows(t *testing.T) {
	rows := []struct {
		label     string
		seed      *roomRow
		insert    roomRow
		wantError string
	}{
		{
			label:     "duplicate live name key",
			seed:      &roomRow{id: "room-1", name: "Meeting", nameKey: "meeting", capacity: 4},
			insert:    roomRow{id: "room-2", name: "MEETING", nameKey: "meeting", capacity: 4},
			wantError: "UNIQUE constraint failed",
		},
		{
			label:     "capacity zero",
			insert:    roomRow{id: "room-1", name: "Meeting", nameKey: "meeting", capacity: 0},
			wantError: "CHECK constraint failed",
		},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			testStore := openTestStore(t)
			if row.seed != nil {
				if err := insertRoomRow(testStore.db, *row.seed); err != nil {
					t.Fatalf("insert seed room: %v", err)
				}
			}
			err := insertRoomRow(testStore.db, row.insert)
			if err == nil {
				t.Fatal("insert succeeded, want the schema to refuse the row")
			}
			if !strings.Contains(err.Error(), row.wantError) {
				t.Fatalf("insert error = %v, want it to contain %q", err, row.wantError)
			}
		})
	}
}
