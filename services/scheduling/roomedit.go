package scheduling

import (
	"context"
	"time"

	"roombooking/services/accounts"
)

func (s *Service) EditRoom(ctx context.Context, caller accounts.Caller, id RoomID, input RoomInput) (Room, error) {
	name, capacity, hours, err := parseRoom(input)
	if err != nil {
		return Room{}, err
	}
	if err := requireAdmin(caller); err != nil {
		return Room{}, err
	}
	edit := Room{Name: name, Capacity: capacity, Hours: hours}
	var edited Room
	err = s.store.InWriteTx(ctx, func(tx WriteTx) error {
		var editErr error
		edited, editErr = s.editInTx(ctx, tx, id, edit, s.now())
		return editErr
	})
	return edited, err
}

func (s *Service) editInTx(ctx context.Context, tx WriteTx, id RoomID, edit Room, now time.Time) (Room, error) {
	current, err := tx.FindRoom(ctx, id)
	if err != nil {
		return Room{}, err
	}
	counts, err := tx.FutureSlotCounts(ctx, current.ID, now)
	if err != nil {
		return Room{}, err
	}
	if slot, stranded := firstStrandedSlot(counts, edit.Capacity, edit.Hours, s.location); stranded {
		return Room{}, &StrandedBookingsError{Slot: slot}
	}
	edit.ID = current.ID
	if err = tx.UpdateRoom(ctx, edit, roomNameKey(edit.Name)); err != nil {
		return Room{}, err
	}
	if edit.Capacity > current.Capacity {
		if err = s.promoteIntoNewSeats(ctx, tx, edit, now); err != nil {
			return Room{}, err
		}
	}
	return edit, nil
}

func (s *Service) promoteIntoNewSeats(ctx context.Context, tx WriteTx, room Room, now time.Time) error {
	slots, err := tx.FutureWaitingSlots(ctx, room.ID, now)
	if err != nil {
		return err
	}
	for _, slot := range slots {
		if err = s.promoteWaiters(ctx, tx, room, slot, now); err != nil {
			return err
		}
	}
	return nil
}
