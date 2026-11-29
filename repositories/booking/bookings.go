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
	holdsConfirmedQuery          = `SELECT EXISTS (SELECT 1 FROM bookings WHERE user_id = ? AND slot_start = ? AND status = ? AND id <> ?)`
	moveBookingQuery             = `UPDATE bookings SET room_id = ?, slot_start = ? WHERE id = ? RETURNING id, room_id, user_id, slot_start, status, created_at, cancelled_at`
	countConfirmedQuery          = `SELECT COUNT(*) FROM bookings WHERE room_id = ? AND slot_start = ? AND status = ?`
	insertBookingQuery           = `INSERT INTO bookings (room_id, user_id, slot_start, status, created_at) VALUES (?, ?, ?, ?, ?) RETURNING id`
	ownConfirmedEndingAfterQuery = `SELECT b.id, b.room_id, r.name, b.slot_start, b.status, b.created_at FROM bookings AS b JOIN rooms AS r ON r.id = b.room_id WHERE b.user_id = ? AND b.status = ? AND b.slot_start + ? > ? ORDER BY b.slot_start, b.id`
	slotOccupancyQuery           = `SELECT slot_start, user_id FROM bookings WHERE room_id = ? AND status = ? AND slot_start >= ? AND slot_start < ? ORDER BY slot_start, id`
	findBookingQuery             = `SELECT id, room_id, user_id, slot_start, status, created_at, cancelled_at FROM bookings WHERE id = ?`
	writeStatusQuery             = `UPDATE bookings SET status = ?, cancelled_at = ? WHERE id = ? RETURNING id, room_id, user_id, slot_start, status, created_at, cancelled_at`
	futureConfirmedCountsQuery   = `SELECT slot_start, COUNT(*) FROM bookings WHERE room_id = ? AND status = ? AND slot_start > ? GROUP BY slot_start`
	hasFutureConfirmedQuery      = `SELECT EXISTS (SELECT 1 FROM bookings WHERE room_id = ? AND status = ? AND slot_start > ?)`
)

type rowScanner interface {
	Scan(dest ...any) error
}

type bookingTx struct {
	tx *sql.Tx
}

func (t *bookingTx) FindLiveRoom(ctx context.Context, id booking.RoomID) (booking.Room, error) {
	return findLiveRoom(ctx, t.tx, id)
}

func (t *bookingTx) HoldsConfirmedAtExcept(ctx context.Context, hold booking.ConfirmedHold) (bool, error) {
	var held bool
	err := t.tx.QueryRowContext(ctx, holdsConfirmedQuery,
		int64(hold.User),
		hold.Slot.UnixStart(),
		string(booking.StatusConfirmed),
		int64(hold.Except),
	).Scan(&held)
	if err != nil {
		return false, fmt.Errorf("check held booking: %w", err)
	}
	return held, nil
}

func (t *bookingTx) MoveBooking(ctx context.Context, move booking.BookingMove) (booking.Booking, error) {
	moved, err := scanBooking(t.tx.QueryRowContext(ctx, moveBookingQuery,
		int64(move.RoomID),
		move.Slot.UnixStart(),
		int64(move.ID),
	))
	if sqlite.IsUniqueViolation(err) {
		return booking.Booking{}, booking.ErrAlreadyBookedThisHour
	}
	if err != nil {
		return booking.Booking{}, fmt.Errorf("move booking: %w", err)
	}
	return moved, nil
}

func (t *bookingTx) CountConfirmed(ctx context.Context, room booking.RoomID, slot booking.Slot) (int, error) {
	var taken int
	err := t.tx.QueryRowContext(ctx, countConfirmedQuery, int64(room), slot.UnixStart(), string(booking.StatusConfirmed)).Scan(&taken)
	if err != nil {
		return 0, fmt.Errorf("count confirmed bookings: %w", err)
	}
	return taken, nil
}

func (t *bookingTx) FutureConfirmedCounts(ctx context.Context, room booking.RoomID, after time.Time) (counts map[int64]int, err error) {
	rows, err := t.tx.QueryContext(ctx, futureConfirmedCountsQuery, int64(room), string(booking.StatusConfirmed), after.Unix())
	if err != nil {
		return nil, fmt.Errorf("query future confirmed counts: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	counts = make(map[int64]int)
	for rows.Next() {
		var slotStart int64
		var taken int
		if err := rows.Scan(&slotStart, &taken); err != nil {
			return nil, fmt.Errorf("scan future confirmed count: %w", err)
		}
		counts[slotStart] = taken
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read future confirmed counts: %w", err)
	}
	return counts, nil
}

func (t *bookingTx) HasFutureConfirmed(ctx context.Context, room booking.RoomID, after time.Time) (bool, error) {
	var held bool
	err := t.tx.QueryRowContext(ctx, hasFutureConfirmedQuery, int64(room), string(booking.StatusConfirmed), after.Unix()).Scan(&held)
	if err != nil {
		return false, fmt.Errorf("check future confirmed bookings: %w", err)
	}
	return held, nil
}

func (t *bookingTx) FindBooking(ctx context.Context, id booking.BookingID) (booking.Booking, error) {
	found, err := scanBooking(t.tx.QueryRowContext(ctx, findBookingQuery, int64(id)))
	if errors.Is(err, sql.ErrNoRows) {
		return booking.Booking{}, booking.ErrBookingNotFound
	}
	if err != nil {
		return booking.Booking{}, fmt.Errorf("find booking: %w", err)
	}
	return found, nil
}

func (t *bookingTx) WriteStatus(ctx context.Context, change booking.StatusChange) (booking.Booking, error) {
	written, err := scanBooking(t.tx.QueryRowContext(ctx, writeStatusQuery,
		string(change.Status),
		cancelledAtColumn(change),
		int64(change.ID),
	))
	if err != nil {
		return booking.Booking{}, fmt.Errorf("write booking status: %w", err)
	}
	return written, nil
}

func cancelledAtColumn(change booking.StatusChange) sql.NullInt64 {
	if change.Status != booking.StatusCancelled {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: change.At.Unix(), Valid: true}
}

func scanBooking(row rowScanner) (booking.Booking, error) {
	var id, roomID, userID, slotStart, createdAt int64
	var status string
	var cancelledAt sql.NullInt64
	if err := row.Scan(&id, &roomID, &userID, &slotStart, &status, &createdAt, &cancelledAt); err != nil {
		return booking.Booking{}, err
	}
	found := booking.Booking{
		ID:        booking.BookingID(id),
		RoomID:    booking.RoomID(roomID),
		UserID:    accounts.UserID(userID),
		Slot:      booking.SlotAt(slotStart),
		Status:    booking.BookingStatus(status),
		CreatedAt: time.Unix(createdAt, 0).UTC(),
	}
	if cancelledAt.Valid {
		found.CancelledAt = time.Unix(cancelledAt.Int64, 0).UTC()
	}
	return found, nil
}

func (t *bookingTx) InsertBooking(ctx context.Context, newBooking booking.NewBooking) (booking.Booking, error) {
	var id int64
	err := t.tx.QueryRowContext(ctx, insertBookingQuery,
		int64(newBooking.RoomID),
		int64(newBooking.UserID),
		newBooking.Slot.UnixStart(),
		string(booking.StatusConfirmed),
		newBooking.CreatedAt.Unix(),
	).Scan(&id)
	if sqlite.IsUniqueViolation(err) {
		return booking.Booking{}, booking.ErrAlreadyBookedThisHour
	}
	if err != nil {
		return booking.Booking{}, fmt.Errorf("insert booking: %w", err)
	}
	return booking.Booking{
		ID:        booking.BookingID(id),
		RoomID:    newBooking.RoomID,
		UserID:    newBooking.UserID,
		Slot:      newBooking.Slot,
		Status:    booking.StatusConfirmed,
		CreatedAt: newBooking.CreatedAt,
	}, nil
}

func (s *Store) ListOwnConfirmedEndingAfter(ctx context.Context, user accounts.UserID, endsAfter time.Time) (own []booking.OwnBooking, err error) {
	slotSeconds := int64(booking.SlotLength / time.Second)
	rows, err := s.db.QueryContext(ctx, ownConfirmedEndingAfterQuery, int64(user), string(booking.StatusConfirmed), slotSeconds, endsAfter.Unix())
	if err != nil {
		return nil, fmt.Errorf("list own bookings: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var id, roomID, slotStart, createdAt int64
		var roomName, status string
		if err := rows.Scan(&id, &roomID, &roomName, &slotStart, &status, &createdAt); err != nil {
			return nil, fmt.Errorf("scan own booking: %w", err)
		}
		own = append(own, booking.OwnBooking{
			Booking: booking.Booking{
				ID:        booking.BookingID(id),
				RoomID:    booking.RoomID(roomID),
				UserID:    user,
				Slot:      booking.SlotAt(slotStart),
				Status:    booking.BookingStatus(status),
				CreatedAt: time.Unix(createdAt, 0).UTC(),
			},
			RoomName: roomName,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read own bookings: %w", err)
	}
	return own, nil
}

func (s *Store) SlotOccupancy(ctx context.Context, room booking.RoomID, from, to time.Time) (occupancy map[int64][]accounts.UserID, err error) {
	rows, err := s.db.QueryContext(ctx, slotOccupancyQuery, int64(room), string(booking.StatusConfirmed), from.Unix(), to.Unix())
	if err != nil {
		return nil, fmt.Errorf("query slot occupancy: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	occupancy = make(map[int64][]accounts.UserID)
	for rows.Next() {
		var slotStart, userID int64
		if err := rows.Scan(&slotStart, &userID); err != nil {
			return nil, fmt.Errorf("scan slot occupancy: %w", err)
		}
		occupancy[slotStart] = append(occupancy[slotStart], accounts.UserID(userID))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read slot occupancy: %w", err)
	}
	return occupancy, nil
}
