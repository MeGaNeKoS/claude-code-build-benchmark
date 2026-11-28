package booking

import (
	"testing"

	"roombooking/services/accounts"
)

func TestPromoteLeavesTheSeatEmptyWhen(t *testing.T) {
	roomA := Room{ID: promotionRoomA, Capacity: 1}
	rows := []struct {
		label        string
		queue        SlotQueue
		capacity     int
		wantAccounts []accounts.AccountID
		wantEnded    []endedWant
	}{
		{
			label:        "nobody is waiting",
			queue:        promotionSlot(roomA, 0),
			capacity:     1,
			wantAccounts: nil,
			wantEnded:    nil,
		},
		{
			label:        "no seat is free",
			queue:        promotionSlot(roomA, 1, queuedAt("entry-1", "account-1", promotionRoomA, 9, false)),
			capacity:     1,
			wantAccounts: nil,
			wantEnded:    nil,
		},
		{
			label: "every waiter holds the hour",
			queue: promotionSlot(roomA, 0,
				queuedAt("entry-1", "account-1", promotionRoomA, 9, true),
				queuedAt("entry-2", "account-2", promotionRoomA, 10, true)),
			capacity:     2,
			wantAccounts: nil,
			wantEnded:    []endedWant{{"entry-1", EntryDropped}, {"entry-2", EntryDropped}},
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
