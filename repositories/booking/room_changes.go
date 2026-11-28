package booking

import (
	"context"
	"database/sql"
	"time"

	"roombooking/services/booking"
)

const futureConfirmedSlotsQuery = `SELECT start_at, COUNT(*) FROM bookings
		WHERE room_id = ? AND state = 'confirmed' AND start_at > ?
		GROUP BY start_at
		ORDER BY start_at`

func (s *Store) ReplaceRoom(ctx context.Context, replace booking.RoomReplace) (replaced booking.RoomReplaceOutcome, err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return booking.RoomReplaceOutcome{}, storeError(err)
	}
	defer rollbackUnlessCommitted(tx, &err)
	view, err := loadRoomEditView(ctx, tx, replace.ID, replace.StartsAfter)
	if err != nil {
		return booking.RoomReplaceOutcome{}, err
	}
	replaced, err = replace.Decide(view)
	if err != nil {
		return booking.RoomReplaceOutcome{}, err
	}
	replaced.Room.CreatedAt = view.Room.CreatedAt
	if err = updateRoom(ctx, tx, replaced.Room); err != nil {
		return booking.RoomReplaceOutcome{}, err
	}
	if err = writePromotion(ctx, tx, replaced.Promotion); err != nil {
		return booking.RoomReplaceOutcome{}, err
	}
	return replaced, storeError(tx.Commit())
}

func (s *Store) DeleteRoom(ctx context.Context, del booking.RoomDelete) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return storeError(err)
	}
	defer rollbackUnlessCommitted(tx, &err)
	view, err := loadRoomEditView(ctx, tx, del.ID, del.StartsAfter)
	if err != nil {
		return err
	}
	dropped, err := del.Decide(view)
	if err != nil {
		return err
	}
	if err = markRoomDeleted(ctx, tx, del.ID, del.DeletedAt); err != nil {
		return err
	}
	if err = endEntries(ctx, tx, dropped); err != nil {
		return err
	}
	return storeError(tx.Commit())
}

func loadRoomEditView(ctx context.Context, tx *sql.Tx, id booking.RoomID, startsAfter time.Time) (booking.RoomEditView, error) {
	room, err := liveRoomByID(ctx, tx, id)
	if err != nil {
		return booking.RoomEditView{}, err
	}
	slots, err := futureConfirmedSlots(ctx, tx, id, startsAfter)
	if err != nil {
		return booking.RoomEditView{}, err
	}
	waiting, err := roomWaitingEntries(ctx, tx, id)
	if err != nil {
		return booking.RoomEditView{}, err
	}
	queues, err := loadRoomQueues(ctx, tx, room, startsAfter)
	if err != nil {
		return booking.RoomEditView{}, err
	}
	return booking.RoomEditView{Room: room, FutureSlots: slots, Waiting: waiting, Queues: queues}, nil
}

func futureConfirmedSlots(ctx context.Context, tx *sql.Tx, id booking.RoomID, startsAfter time.Time) ([]booking.SlotCount, error) {
	rows, err := tx.QueryContext(ctx, futureConfirmedSlotsQuery, string(id), startsAfter.Unix())
	if err != nil {
		return nil, storeError(err)
	}
	return collectRows(rows, scanSlotCount)
}

func scanSlotCount(scanner rowScanner) (booking.SlotCount, error) {
	var startSeconds int64
	var confirmed int
	if err := scanner.Scan(&startSeconds, &confirmed); err != nil {
		return booking.SlotCount{}, err
	}
	return booking.SlotCount{Start: time.Unix(startSeconds, 0).UTC(), Confirmed: confirmed}, nil
}

func updateRoom(ctx context.Context, tx *sql.Tx, room booking.Room) error {
	hours, err := encodeHours(room.Hours)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx,
		`UPDATE rooms SET name = ?, name_key = ?, capacity = ?, opening_hours = ? WHERE id = ?`,
		room.Name, booking.RoomNameKey(room.Name), room.Capacity, hours, string(room.ID))
	return storeError(err)
}

func markRoomDeleted(ctx context.Context, tx *sql.Tx, id booking.RoomID, at time.Time) error {
	_, err := tx.ExecContext(ctx, `UPDATE rooms SET deleted_at = ? WHERE id = ?`, at.Unix(), string(id))
	return storeError(err)
}
