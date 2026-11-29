package scheduling

import (
	"context"
	"time"

	"roombooking/services/accounts"
)

func (s *Service) DeleteRoom(ctx context.Context, caller accounts.Caller, id RoomID) error {
	if err := requireAdmin(caller); err != nil {
		return err
	}
	return s.store.InWriteTx(ctx, func(tx WriteTx) error {
		return s.deleteInTx(ctx, tx, id, s.now())
	})
}

func (s *Service) deleteInTx(ctx context.Context, tx WriteTx, id RoomID, now time.Time) error {
	room, err := tx.FindRoom(ctx, id)
	if err != nil {
		return err
	}
	counts, err := tx.FutureSlotCounts(ctx, room.ID, now)
	if err != nil {
		return err
	}
	if hasFutureBookings(counts) {
		return ErrRoomHasFutureBookings
	}
	return tx.MarkRoomDeleted(ctx, room.ID)
}

func hasFutureBookings(counts []SlotCount) bool {
	return len(counts) > 0
}
