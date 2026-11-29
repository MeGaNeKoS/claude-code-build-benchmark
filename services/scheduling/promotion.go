package scheduling

import (
	"context"
	"time"
)

func fillFreedSeats(ctx context.Context, tx Tx, room Room, slot SlotStart, now time.Time) error {
	if hasStarted(slot, now) {
		return nil
	}
	for {
		entry, found, err := tx.EarliestWaitingEntry(ctx, room.ID, slot)
		if err != nil {
			return err
		}
		if !found {
			return nil
		}
		occupancy, err := tx.SlotOccupancy(ctx, room.ID, slot, entry.AccountID)
		if err != nil {
			return err
		}
		if !hasFreeSeat(occupancy.ConfirmedSeats, room.Capacity) {
			return nil
		}
		if err := settleWaiter(ctx, tx, room, entry, waitlistOutcomeFor(occupancy), now); err != nil {
			return err
		}
	}
}

func settleWaiter(ctx context.Context, tx Tx, room Room, entry WaitlistEntry, outcome WaitlistOutcome, now time.Time) error {
	if outcome == WaitlistOutcomePromoted {
		_, err := tx.InsertBooking(ctx, NewBooking{
			RoomID:    room.ID,
			AccountID: entry.AccountID,
			SlotStart: entry.SlotStart,
			CreatedAt: now,
		})
		if err != nil {
			return err
		}
	}
	resolved, err := resolveWaitlistEntry(entry, outcome)
	if err != nil {
		return err
	}
	return tx.SaveWaitlistStatus(ctx, resolved)
}

func hasFreeSeat(confirmedSeats int, capacity Capacity) bool {
	return confirmedSeats < int(capacity)
}
