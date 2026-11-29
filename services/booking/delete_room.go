package booking

import (
	"context"

	"roombooking/services/accounts"
)

func (s *Service) DeleteRoom(ctx context.Context, caller accounts.Caller, id RoomID) error {
	if err := requireAdmin(caller); err != nil {
		return err
	}
	return s.store.Atomically(ctx, func(tx Tx) error {
		return s.deleteRoomInTransaction(ctx, tx, id)
	})
}

func (s *Service) deleteRoomInTransaction(ctx context.Context, tx Tx, id RoomID) error {
	if _, err := tx.FindLiveRoom(ctx, id); err != nil {
		return err
	}
	now := s.clock()
	hasFuture, err := tx.HasFutureConfirmed(ctx, id, now)
	if err != nil {
		return err
	}
	if hasFuture {
		return ErrRoomHasFutureBookings
	}
	return tx.MarkRoomDeleted(ctx, id, now)
}
