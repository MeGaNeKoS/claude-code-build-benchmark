package booking

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"roombooking/services/booking"
)

const (
	confirmedInRoomAtStartExceptQuery = `SELECT COUNT(*) FROM bookings WHERE room_id = ? AND start_at = ? AND state = 'confirmed' AND id <> ?`

	waitingInRoomAtStartQuery = `SELECT ` + waitingEntryColumns + ` FROM waiting_entries
			WHERE room_id = ? AND start_at = ? AND state = 'waiting'
			ORDER BY joined_at, id`

	roomWaitingStartsAfterQuery = `SELECT DISTINCT start_at FROM waiting_entries
			WHERE room_id = ? AND state = 'waiting' AND start_at > ?
			ORDER BY start_at`
)

func loadVacatedQueue(ctx context.Context, tx *sql.Tx, current booking.Booking) (booking.SlotQueue, error) {
	room, err := liveRoomByID(ctx, tx, current.RoomID)
	if errors.Is(err, booking.ErrRoomNotFound) {
		return booking.SlotQueue{Start: current.Start}, nil
	}
	if err != nil {
		return booking.SlotQueue{}, err
	}
	return loadSlotQueue(ctx, tx, room, current.Start, current.ID)
}

func loadRoomQueues(ctx context.Context, tx *sql.Tx, room booking.Room, startsAfter time.Time) ([]booking.SlotQueue, error) {
	rows, err := tx.QueryContext(ctx, roomWaitingStartsAfterQuery, string(room.ID), startsAfter.Unix())
	if err != nil {
		return nil, storeError(err)
	}
	starts, err := collectRows(rows, scanStart)
	if err != nil {
		return nil, err
	}
	queues := make([]booking.SlotQueue, 0, len(starts))
	for _, start := range starts {
		queue, err := loadSlotQueue(ctx, tx, room, start, "")
		if err != nil {
			return nil, err
		}
		queues = append(queues, queue)
	}
	return queues, nil
}

func loadSlotQueue(ctx context.Context, tx *sql.Tx, room booking.Room, start time.Time, vacated booking.BookingID) (booking.SlotQueue, error) {
	confirmed, err := countRows(ctx, tx, confirmedInRoomAtStartExceptQuery, string(room.ID), start.Unix(), string(vacated))
	if err != nil {
		return booking.SlotQueue{}, err
	}
	waiting, err := waitingInRoomAtStart(ctx, tx, room.ID, start)
	if err != nil {
		return booking.SlotQueue{}, err
	}
	var queued []booking.QueuedEntry
	for _, entry := range waiting {
		entryQueue, err := queuedEntry(ctx, tx, entry, vacated)
		if err != nil {
			return booking.SlotQueue{}, err
		}
		queued = append(queued, entryQueue)
	}
	return booking.SlotQueue{Room: room, Start: start, Confirmed: confirmed, Waiting: queued}, nil
}

func queuedEntry(ctx context.Context, tx *sql.Tx, entry booking.WaitingEntry, vacated booking.BookingID) (booking.QueuedEntry, error) {
	holding, err := countRows(ctx, tx, accountHoldsStartQuery, string(entry.Account), entry.Start.Unix(), string(vacated))
	if err != nil {
		return booking.QueuedEntry{}, err
	}
	holderWaiting, err := holderWaitingEntries(ctx, tx, entry.Account, entry.Start)
	if err != nil {
		return booking.QueuedEntry{}, err
	}
	return booking.QueuedEntry{Entry: entry, HoldsHour: holding > 0, OtherWaiting: withoutEntry(holderWaiting, entry.ID)}, nil
}

func withoutEntry(entries []booking.WaitingEntry, id booking.EntryID) []booking.WaitingEntry {
	var others []booking.WaitingEntry
	for _, entry := range entries {
		if entry.ID != id {
			others = append(others, entry)
		}
	}
	return others
}

func waitingInRoomAtStart(ctx context.Context, tx *sql.Tx, room booking.RoomID, start time.Time) ([]booking.WaitingEntry, error) {
	rows, err := tx.QueryContext(ctx, waitingInRoomAtStartQuery, string(room), start.Unix())
	if err != nil {
		return nil, storeError(err)
	}
	return collectRows(rows, scanWaitingEntry)
}

func scanStart(scanner rowScanner) (time.Time, error) {
	var startSeconds int64
	if err := scanner.Scan(&startSeconds); err != nil {
		return time.Time{}, err
	}
	return time.Unix(startSeconds, 0).UTC(), nil
}

func writePromotion(ctx context.Context, tx *sql.Tx, promotion booking.Promotion) error {
	for _, promoted := range promotion.Bookings {
		if err := insertBooking(ctx, tx, promoted); err != nil {
			return err
		}
	}
	return endEntries(ctx, tx, promotion.Ended)
}
