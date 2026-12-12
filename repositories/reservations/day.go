package reservations

import (
	"context"
	"database/sql"
	"errors"

	"room-booking/services/accounts"
	reservationservice "room-booking/services/reservations"
)

func (s *Store) DaySnapshot(ctx context.Context, window reservationservice.DayWindow) (_ reservationservice.DaySnapshot, err error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return reservationservice.DaySnapshot{}, storageError("begin day snapshot", err)
	}
	defer rollback(tx, &err)
	rooms, err := dayRooms(ctx, tx, window)
	if err != nil {
		return reservationservice.DaySnapshot{}, err
	}
	bookings, err := dayBookings(ctx, tx, window)
	if err != nil {
		return reservationservice.DaySnapshot{}, err
	}
	return reservationservice.DaySnapshot{Rooms: rooms, Bookings: bookings}, nil
}

func dayRooms(ctx context.Context, tx *sql.Tx, window reservationservice.DayWindow) ([]reservationservice.Room, error) {
	const exists = `
		(r.deleted_at IS NULL OR EXISTS (
			SELECT 1 FROM bookings b WHERE b.room_id = r.id AND b.starts_at >= ? AND b.starts_at < ? AND b.starts_at <= ?
		))`
	arguments := []any{window.From.Unix(), window.Until.Unix(), window.Now.Unix()}
	if window.RoomID != nil {
		return queryRooms(ctx, tx, exists+" AND r.id = ?", append(arguments, *window.RoomID)...)
	}
	return queryRooms(ctx, tx, exists, arguments...)
}

func dayBookings(ctx context.Context, tx *sql.Tx, window reservationservice.DayWindow) (_ []reservationservice.DayBooking, err error) {
	query := "SELECT " + bookingColumns + `, a.email FROM bookings b JOIN accounts a ON b.account_id = a.id
		WHERE b.starts_at >= ? AND b.starts_at < ?`
	args := []any{window.From.Unix(), window.Until.Unix()}
	if window.RoomID != nil {
		query += " AND b.room_id = ?"
		args = append(args, *window.RoomID)
	}
	rows, err := tx.QueryContext(ctx, query+" ORDER BY b.starts_at, b.id", args...)
	if err != nil {
		return nil, storageError("read day bookings", err)
	}
	defer closeRows(rows, &err)
	var bookings []reservationservice.DayBooking
	for rows.Next() {
		var email string
		booking, err := scanBooking(rows, &email)
		if err != nil {
			return nil, storageError("scan day booking", err)
		}
		address, err := storedBookingEmail(email)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, reservationservice.DayBooking{Booking: booking, Email: address})
	}
	if err := rows.Err(); err != nil {
		return nil, storageError("iterate day bookings", err)
	}
	return bookings, nil
}

func storedBookingEmail(raw string) (accounts.Email, error) {
	email, invalid := accounts.ParseEmail(raw)
	if invalid != nil || string(email) != raw {
		return "", errors.New("stored booking email is invalid")
	}
	return email, nil
}
