package booking

import (
	"context"
	"testing"
	"time"
)

func TestCheckJoinAcceptsSlotWithNoSeatLeft(t *testing.T) {
	rows := []struct {
		label string
		view  JoinView
	}{
		{"single seat taken", JoinView{Slot: SlotView{Room: Room{ID: "room-1", Capacity: 1, Hours: openEveryDay}, Confirmed: 1}}},
		{"two seats both taken", JoinView{Slot: SlotView{Room: Room{ID: "room-1", Capacity: 2, Hours: openEveryDay}, Confirmed: 2}}},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			start := time.Date(2026, time.June, 2, 10, 0, 0, 0, time.UTC)
			now := mustParseInstant(t, joinNowText)
			if err := checkJoin(row.view, start, now, time.UTC); err != nil {
				t.Fatalf("checkJoin = %v, want nil", err)
			}
		})
	}
}

func TestJoinWaitlistStoresAndReturnsAWaitingEntry(t *testing.T) {
	store := fullRoomStore()
	service := rigWithEmails(store, &fakeEmails{}, mustEntryJoinedAt(t))

	entry, err := service.JoinWaitlist(context.Background(), testCaller, "room-1", juneAt(2, 10))
	if err != nil {
		t.Fatalf("JoinWaitlist: %v", err)
	}
	want := WaitingEntry{ID: "booking-1", Account: "account-1", RoomID: "room-1", Start: juneAt(2, 10), State: EntryWaiting, JoinedAt: mustEntryJoinedAt(t)}
	if !sameEntry(entry, want) {
		t.Fatalf("returned entry = %+v, want %+v", entry, want)
	}
	if len(store.entries) != 1 || !sameEntry(store.entries[0], want) {
		t.Fatalf("stored entries = %+v, want the one returned entry", store.entries)
	}
}

func TestJoinWaitlistAcceptsAfterAnEarlierEntryWasWithdrawn(t *testing.T) {
	store := fullRoomStore()
	store.entries = []WaitingEntry{entryAt("entry-old", "account-1", "room-1", juneAt(2, 10), EntryWithdrawn)}
	service := rigWithEmails(store, &fakeEmails{}, mustEntryJoinedAt(t))

	if _, err := service.JoinWaitlist(context.Background(), testCaller, "room-1", juneAt(2, 10)); err != nil {
		t.Fatalf("JoinWaitlist after a withdrawn entry: %v", err)
	}
	if len(store.entries) != 2 {
		t.Fatalf("stored %d entries, want the withdrawn one and the new one", len(store.entries))
	}
}
