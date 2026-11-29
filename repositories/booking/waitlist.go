package bookingrepo

import (
	"context"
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
)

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
