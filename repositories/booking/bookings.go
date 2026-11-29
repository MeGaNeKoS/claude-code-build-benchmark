package bookingrepo

import (
	"context"
	"database/sql"
	"fmt"

	"roombooking/infrastructure/sqlite"
	"roombooking/services/accounts"
	"roombooking/services/booking"
)

const (
	holdsConfirmedQuery = `SELECT EXISTS (SELECT 1 FROM bookings WHERE user_id = ? AND slot_start = ? AND status = ?)`
	countConfirmedQuery = `SELECT COUNT(*) FROM bookings WHERE room_id = ? AND slot_start = ? AND status = ?`
	insertBookingQuery  = `INSERT INTO bookings (room_id, user_id, slot_start, status, created_at) VALUES (?, ?, ?, ?, ?) RETURNING id`
)

type bookingTx struct {
	tx *sql.Tx
}

func (t *bookingTx) FindLiveRoom(ctx context.Context, id booking.RoomID) (booking.Room, error) {
	return findLiveRoom(ctx, t.tx, id)
}

func (t *bookingTx) HoldsConfirmedAt(ctx context.Context, user accounts.UserID, slot booking.Slot) (bool, error) {
	var held bool
	err := t.tx.QueryRowContext(ctx, holdsConfirmedQuery, int64(user), slot.UnixStart(), string(booking.StatusConfirmed)).Scan(&held)
	if err != nil {
		return false, fmt.Errorf("check held booking: %w", err)
	}
	return held, nil
}

func (t *bookingTx) CountConfirmed(ctx context.Context, room booking.RoomID, slot booking.Slot) (int, error) {
	var taken int
	err := t.tx.QueryRowContext(ctx, countConfirmedQuery, int64(room), slot.UnixStart(), string(booking.StatusConfirmed)).Scan(&taken)
	if err != nil {
		return 0, fmt.Errorf("count confirmed bookings: %w", err)
	}
	return taken, nil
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
