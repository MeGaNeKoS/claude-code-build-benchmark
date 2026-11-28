package booking

import (
	"context"
	"testing"
	"time"
)

func TestWithdrawEntryEndsAWaitingEntryForItsOwner(t *testing.T) {
	store := fullRoomStore()
	store.entries = []WaitingEntry{entryAt("entry-1", "account-1", "room-1", juneAt(2, 10), EntryWaiting)}
	now := mustEntryJoinedAt(t)
	service := rigWithEmails(store, &fakeEmails{}, now)

	withdrawn, err := service.WithdrawEntry(context.Background(), testCaller, "entry-1")
	if err != nil {
		t.Fatalf("WithdrawEntry: %v", err)
	}
	if withdrawn.State != EntryWithdrawn || !withdrawn.EndedAt.Equal(now) {
		t.Fatalf("returned entry = %+v, want state withdrawn ended at %s", withdrawn, now)
	}
	if store.entries[0].State != EntryWithdrawn || !store.entries[0].EndedAt.Equal(now) {
		t.Fatalf("stored entry = %+v, want state withdrawn ended at %s", store.entries[0], now)
	}
}

func TestWithdrawEntryAcceptsAWaitingEntryWhoseSlotStarted(t *testing.T) {
	store := fullRoomStore()
	store.entries = []WaitingEntry{entryAt("entry-1", "account-1", "room-1", time.Date(2026, time.June, 1, 7, 0, 0, 0, time.UTC), EntryWaiting)}
	service := rigWithEmails(store, &fakeEmails{}, mustEntryJoinedAt(t))

	withdrawn, err := service.WithdrawEntry(context.Background(), testCaller, "entry-1")
	if err != nil {
		t.Fatalf("WithdrawEntry after the slot started: %v", err)
	}
	if withdrawn.State != EntryWithdrawn {
		t.Fatalf("state = %s, want withdrawn", withdrawn.State)
	}
}
