package booking

import (
	"context"
	"testing"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

func waitingEntryAt(id, room, account string, start, joined time.Time) waitingEntryFixture {
	return waitingEntryFixture{
		id:            id,
		roomID:        room,
		accountID:     account,
		state:         "waiting",
		startSeconds:  start.Unix(),
		joinedSeconds: joined.Unix(),
	}
}

func waitingForPromotion(id, account string, start time.Time) waitingEntryFixture {
	return waitingEntryAt(id, "room-1", account, start, bookingTestNow().Add(-time.Hour))
}

func entryStatesOf(t *testing.T, store *Store, account accounts.AccountID) map[booking.EntryID]booking.EntryState {
	t.Helper()
	listings, err := store.EntriesOf(context.Background(), account, bookingTestNow(), bookingTestNow().AddDate(0, 1, 0))
	if err != nil {
		t.Fatalf("EntriesOf %s: %v", account, err)
	}
	states := make(map[booking.EntryID]booking.EntryState, len(listings))
	for _, listing := range listings {
		states[listing.Entry.ID] = listing.Entry.State
	}
	return states
}
