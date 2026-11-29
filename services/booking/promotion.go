package booking

import (
	"context"
	"time"
)

type promotionRequest struct {
	room Room
	slot Slot
	now  time.Time
}

func releaseSeat(ctx context.Context, tx Tx, roomID RoomID, slot Slot, now time.Time) error {
	room, err := tx.FindLiveRoom(ctx, roomID)
	if err != nil {
		return err
	}
	return promoteWaiters(ctx, tx, promotionRequest{room: room, slot: slot, now: now})
}

func promoteIntoNewSeats(ctx context.Context, tx Tx, room Room, now time.Time) error {
	slots, err := tx.SlotsWithWaiters(ctx, room.ID, now)
	if err != nil {
		return err
	}
	for _, slot := range slots {
		if err := promoteWaiters(ctx, tx, promotionRequest{room: room, slot: slot, now: now}); err != nil {
			return err
		}
	}
	return nil
}

func promoteWaiters(ctx context.Context, tx Tx, request promotionRequest) error {
	taken, err := tx.CountConfirmed(ctx, request.room.ID, request.slot)
	if err != nil {
		return err
	}
	for free := request.room.Capacity - taken; free > 0; free-- {
		promoted, err := promoteFirstEligibleWaiter(ctx, tx, request)
		if err != nil {
			return err
		}
		if !promoted {
			return nil
		}
	}
	return nil
}

func promoteFirstEligibleWaiter(ctx context.Context, tx Tx, request promotionRequest) (bool, error) {
	for {
		next, found, err := tx.FirstWaiter(ctx, request.room.ID, request.slot)
		if err != nil || !found {
			return false, err
		}
		if err := tx.DeleteWaitlistEntry(ctx, next); err != nil {
			return false, err
		}
		held, err := tx.HoldsConfirmedAtExcept(ctx, ConfirmedHold{User: next.UserID, Slot: request.slot, Except: noBooking})
		if err != nil {
			return false, err
		}
		if held {
			continue
		}
		if _, err := tx.InsertBooking(ctx, NewBooking{RoomID: request.room.ID, UserID: next.UserID, Slot: request.slot, CreatedAt: request.now}); err != nil {
			return false, err
		}
		return true, nil
	}
}
