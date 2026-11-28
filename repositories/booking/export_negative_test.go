package booking

import (
	"context"
	"errors"
	"testing"

	"roombooking/services/booking"
)

func TestExportPageLeavesOutWaitingEntries(t *testing.T) {
	ts := openTestStore(t)
	seedAccounts(t, ts.db, "account-b")
	mustCreateRoom(t, ts.store, "room-1", "Meeting", 4)
	mustInsertWaitingEntry(t, ts.db, waitingEntryFixture{
		id: "entry-1", roomID: "room-1", accountID: "account-b", state: "waiting",
		startSeconds: slotAt(9).Unix(), joinedSeconds: 100,
	})

	listings := mustExportPage(t, ts.store, exportWindow(9, 11))

	if len(listings) != 0 {
		t.Fatalf("ExportPage returned %v for a waiting entry, want none", listingIDs(listings))
	}
}

func TestRoomInHistoryRefusesAnUnknownRoom(t *testing.T) {
	ts := openTestStore(t)
	seedExportOrdering(t, ts)

	_, err := ts.store.RoomInHistory(context.Background(), booking.RoomID("room-missing"))

	if !errors.Is(err, booking.ErrRoomNotFound) {
		t.Fatalf("RoomInHistory error = %v, want ErrRoomNotFound", err)
	}
}
