package booking

import (
	"context"
	"errors"
	"testing"

	"roombooking/services/accounts"
)

func TestWithdrawEntryRefusesAndStoresNothing(t *testing.T) {
	rows := []struct {
		label     string
		owner     accounts.AccountID
		state     EntryState
		id        EntryID
		want      error
		wantState EntryState
	}{
		{"another account's waiting entry", "account-2", EntryWaiting, "entry-1", ErrEntryNotFound, EntryWaiting},
		{"another account's withdrawn entry", "account-2", EntryWithdrawn, "entry-1", ErrEntryNotFound, EntryWithdrawn},
		{"own promoted entry", "account-1", EntryPromoted, "entry-1", ErrEntryNotWaiting, EntryPromoted},
		{"own withdrawn entry", "account-1", EntryWithdrawn, "entry-1", ErrEntryNotWaiting, EntryWithdrawn},
		{"own dropped entry", "account-1", EntryDropped, "entry-1", ErrEntryNotWaiting, EntryDropped},
		{"own expired entry", "account-1", EntryExpired, "entry-1", ErrEntryNotWaiting, EntryExpired},
		{"unknown ID", "account-1", EntryWaiting, "entry-9", ErrEntryNotFound, EntryWaiting},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			store := fullRoomStore()
			store.entries = []WaitingEntry{entryAt("entry-1", row.owner, "room-1", juneAt(2, 10), row.state)}
			service := rigWithEmails(store, &fakeEmails{}, mustEntryJoinedAt(t))

			_, err := service.WithdrawEntry(context.Background(), testCaller, row.id)
			if !errors.Is(err, row.want) {
				t.Fatalf("WithdrawEntry = %v, want %v", err, row.want)
			}
			stored := store.entries[0]
			if stored.State != row.wantState || !stored.EndedAt.IsZero() {
				t.Fatalf("stored entry = %+v, want state %s and not ended", stored, row.wantState)
			}
		})
	}
}
