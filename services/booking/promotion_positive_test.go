package booking

import (
	"testing"

	"roombooking/services/accounts"
)

func TestPromoteBooksTheOldestEligibleWaiters(t *testing.T) {
	roomA := Room{ID: promotionRoomA, Capacity: 1}
	rows := []struct {
		label        string
		queue        SlotQueue
		capacity     int
		wantAccounts []accounts.AccountID
		wantEnded    []endedWant
	}{
		{
			label:        "one seat, one eligible waiter",
			queue:        promotionSlot(roomA, 0, queuedAt("entry-1", "account-1", promotionRoomA, 9, false)),
			capacity:     1,
			wantAccounts: []accounts.AccountID{"account-1"},
			wantEnded:    []endedWant{{"entry-1", EntryPromoted}},
		},
		{
			label: "first waiter holds the hour",
			queue: promotionSlot(roomA, 0,
				queuedAt("entry-1", "account-1", promotionRoomA, 9, true),
				queuedAt("entry-2", "account-2", promotionRoomA, 10, false)),
			capacity:     1,
			wantAccounts: []accounts.AccountID{"account-2"},
			wantEnded:    []endedWant{{"entry-1", EntryDropped}, {"entry-2", EntryPromoted}},
		},
		{
			label: "capacity raised to three with four eligible waiters",
			queue: promotionSlot(roomA, 0,
				queuedAt("entry-1", "account-1", promotionRoomA, 9, false),
				queuedAt("entry-2", "account-2", promotionRoomA, 10, false),
				queuedAt("entry-3", "account-3", promotionRoomA, 11, false),
				queuedAt("entry-4", "account-4", promotionRoomA, 12, false)),
			capacity:     3,
			wantAccounts: []accounts.AccountID{"account-1", "account-2", "account-3"},
			wantEnded:    []endedWant{{"entry-1", EntryPromoted}, {"entry-2", EntryPromoted}, {"entry-3", EntryPromoted}},
		},
		{
			label: "promoted person waits in another room at that hour",
			queue: promotionSlot(roomA, 0,
				queuedAt("entry-1", "account-1", promotionRoomA, 9, false,
					waitingEntryAt("entry-b", "account-1", promotionRoomB, 9))),
			capacity:     1,
			wantAccounts: []accounts.AccountID{"account-1"},
			wantEnded:    []endedWant{{"entry-1", EntryPromoted}, {"entry-b", EntryDropped}},
		},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			got, err := runPromotion(promotionRequest{queue: row.queue, capacity: row.capacity})
			if err != nil {
				t.Fatalf("promote: %v", err)
			}
			assertPromotion(t, got, row.wantAccounts, row.wantEnded)
		})
	}
}
