package bookingrepo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"roombooking/infrastructure/sqlite"
	"roombooking/services/accounts"
	"roombooking/services/booking"
)

const (
	insertWaitlistEntryQuery      = `INSERT INTO waitlist_entries (room_id, user_id, slot_start, joined_at) VALUES (?, ?, ?, ?)`
	ownWaitlistStartingAfterQuery = `SELECT w.room_id, r.name, w.user_id, w.slot_start, w.joined_at FROM waitlist_entries AS w JOIN rooms AS r ON r.id = w.room_id WHERE w.user_id = ? AND w.slot_start > ? AND r.deleted_at IS NULL ORDER BY w.slot_start, w.room_id`
	firstWaiterQuery              = `SELECT room_id, user_id, slot_start, joined_at FROM waitlist_entries WHERE room_id = ? AND slot_start = ? ORDER BY joined_at, id LIMIT 1`
	deleteWaitlistEntryQuery      = `DELETE FROM waitlist_entries WHERE room_id = ? AND user_id = ? AND slot_start = ?`
	slotsWithWaitersQuery         = `SELECT DISTINCT slot_start FROM waitlist_entries WHERE room_id = ? AND slot_start > ? ORDER BY slot_start`
)

func (t *bookingTx) SlotsWithWaiters(ctx context.Context, room booking.RoomID, after time.Time) (slots []booking.Slot, err error) {
	rows, err := t.tx.QueryContext(ctx, slotsWithWaitersQuery, int64(room), after.Unix())
	if err != nil {
		return nil, fmt.Errorf("list slots with waiters: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var slotStart int64
		if err := rows.Scan(&slotStart); err != nil {
			return nil, fmt.Errorf("scan slot with waiters: %w", err)
		}
		slots = append(slots, booking.SlotAt(slotStart))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read slots with waiters: %w", err)
	}
	return slots, nil
}

func (t *bookingTx) FirstWaiter(ctx context.Context, room booking.RoomID, slot booking.Slot) (booking.WaitlistEntry, bool, error) {
	entry, err := scanWaitlistEntry(t.tx.QueryRowContext(ctx, firstWaiterQuery, int64(room), slot.UnixStart()))
	if errors.Is(err, sql.ErrNoRows) {
		return booking.WaitlistEntry{}, false, nil
	}
	if err != nil {
		return booking.WaitlistEntry{}, false, fmt.Errorf("find first waiter: %w", err)
	}
	return entry, true, nil
}

func scanWaitlistEntry(row rowScanner) (booking.WaitlistEntry, error) {
	var roomID, userID, slotStart, joinedAt int64
	if err := row.Scan(&roomID, &userID, &slotStart, &joinedAt); err != nil {
		return booking.WaitlistEntry{}, err
	}
	return booking.WaitlistEntry{
		RoomID:   booking.RoomID(roomID),
		UserID:   accounts.UserID(userID),
		Slot:     booking.SlotAt(slotStart),
		JoinedAt: time.Unix(joinedAt, 0).UTC(),
	}, nil
}

func (t *bookingTx) DeleteWaitlistEntry(ctx context.Context, entry booking.WaitlistEntry) error {
	if _, err := t.tx.ExecContext(ctx, deleteWaitlistEntryQuery,
		int64(entry.RoomID),
		int64(entry.UserID),
		entry.Slot.UnixStart(),
	); err != nil {
		return fmt.Errorf("delete waitlist entry: %w", err)
	}
	return nil
}

func (t *bookingTx) InsertWaitlistEntry(ctx context.Context, entry booking.WaitlistEntry) error {
	_, err := t.tx.ExecContext(ctx, insertWaitlistEntryQuery,
		int64(entry.RoomID),
		int64(entry.UserID),
		entry.Slot.UnixStart(),
		entry.JoinedAt.Unix(),
	)
	if sqlite.IsUniqueViolation(err) {
		return booking.ErrAlreadyWaitlisted
	}
	if err != nil {
		return fmt.Errorf("insert waitlist entry: %w", err)
	}
	return nil
}

func (s *Store) ListOwnWaitlistStartingAfter(ctx context.Context, user accounts.UserID, after time.Time) (own []booking.OwnWaitlistEntry, err error) {
	rows, err := s.db.QueryContext(ctx, ownWaitlistStartingAfterQuery, int64(user), after.Unix())
	if err != nil {
		return nil, fmt.Errorf("list own waitlist: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var roomID, userID, slotStart, joinedAt int64
		var roomName string
		if err := rows.Scan(&roomID, &roomName, &userID, &slotStart, &joinedAt); err != nil {
			return nil, fmt.Errorf("scan own waitlist entry: %w", err)
		}
		own = append(own, booking.OwnWaitlistEntry{
			Entry: booking.WaitlistEntry{
				RoomID:   booking.RoomID(roomID),
				UserID:   accounts.UserID(userID),
				Slot:     booking.SlotAt(slotStart),
				JoinedAt: time.Unix(joinedAt, 0).UTC(),
			},
			RoomName: roomName,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read own waitlist: %w", err)
	}
	return own, nil
}
