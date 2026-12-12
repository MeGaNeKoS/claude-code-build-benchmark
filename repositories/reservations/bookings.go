package reservations

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"room-booking/services/accounts"
	reservationservice "room-booking/services/reservations"
)

const bookingColumns = "b.id, b.room_id, b.account_id, b.starts_at, b.ends_at, b.created_at, b.status, b.cancelled_at"

type rowScanner interface {
	Scan(...any) error
}

func scanBooking(row rowScanner, extra ...any) (reservationservice.Booking, error) {
	var booking reservationservice.Booking
	var start, end, created int64
	var cancelled sql.NullInt64
	columns := []any{&booking.ID, &booking.RoomID, &booking.AccountID, &start, &end, &created, &booking.Status, &cancelled}
	if err := row.Scan(append(columns, extra...)...); err != nil {
		return reservationservice.Booking{}, err
	}
	booking.Start = time.Unix(start, 0).UTC()
	booking.End = time.Unix(end, 0).UTC()
	booking.CreatedAt = time.Unix(created, 0).UTC()
	booking.CancelledAt = nullableInstant(cancelled)
	return booking, nil
}

func nullableInstant(seconds sql.NullInt64) *time.Time {
	if !seconds.Valid {
		return nil
	}
	instant := time.Unix(seconds.Int64, 0).UTC()
	return &instant
}

func (w writer) CreateBooking(booking reservationservice.Booking) (reservationservice.BookingID, error) {
	const insert = `
		INSERT INTO bookings (room_id, account_id, starts_at, ends_at, created_at, status)
		VALUES (?, ?, ?, ?, ?, ?) RETURNING id`
	var id reservationservice.BookingID
	err := w.tx.QueryRowContext(w.ctx, insert, booking.RoomID, booking.AccountID, booking.Start.Unix(),
		booking.End.Unix(), booking.CreatedAt.Unix(), booking.Status).Scan(&id)
	if err != nil {
		return 0, storageError("insert booking", err)
	}
	return id, nil
}

func (w writer) Booking(id reservationservice.BookingID) (reservationservice.Booking, error) {
	row := w.tx.QueryRowContext(w.ctx, "SELECT "+bookingColumns+" FROM bookings b WHERE b.id = ?", id)
	booking, err := scanBooking(row)
	if errors.Is(err, sql.ErrNoRows) {
		return reservationservice.Booking{}, reservationservice.ErrNotFound
	}
	if err != nil {
		return reservationservice.Booking{}, storageError("read booking", err)
	}
	return booking, nil
}

func (w writer) CancelBooking(id reservationservice.BookingID, now time.Time) error {
	const update = "UPDATE bookings SET status = ?, cancelled_at = ? WHERE id = ?"
	if _, err := w.tx.ExecContext(w.ctx, update, reservationservice.Cancelled, now.Unix(), id); err != nil {
		return storageError("cancel booking", err)
	}
	return nil
}

func (s *Store) OwnBookings(ctx context.Context, account accounts.ID) (_ []reservationservice.Booking, err error) {
	const own = "SELECT " + bookingColumns + " FROM bookings b WHERE b.account_id = ? ORDER BY b.starts_at, b.id"
	rows, err := s.db.QueryContext(ctx, own, account)
	if err != nil {
		return nil, storageError("read booking history", err)
	}
	defer closeRows(rows, &err)
	bookings := make([]reservationservice.Booking, 0)
	for rows.Next() {
		booking, err := scanBooking(rows)
		if err != nil {
			return nil, storageError("scan booking history", err)
		}
		bookings = append(bookings, booking)
	}
	if err := rows.Err(); err != nil {
		return nil, storageError("iterate booking history", err)
	}
	return bookings, nil
}

func (w writer) MoveBooking(id reservationservice.BookingID, target reservationservice.SlotRequest) error {
	const update = "UPDATE bookings SET room_id = ?, starts_at = ?, ends_at = ? WHERE id = ?"
	if _, err := w.tx.ExecContext(w.ctx, update, target.RoomID, target.Start.Unix(), target.Start.Add(time.Hour).Unix(), id); err != nil {
		return storageError("move booking", err)
	}
	return nil
}

func (w writer) HoldsBooking(account accounts.ID, start time.Time, except reservationservice.BookingID) (bool, error) {
	const query = "SELECT EXISTS(SELECT 1 FROM bookings WHERE account_id = ? AND starts_at = ? AND status = 'confirmed' AND id != ?)"
	var holds bool
	err := w.tx.QueryRowContext(w.ctx, query, account, start.Unix(), except).Scan(&holds)
	if err != nil {
		return false, storageError("check booking overlap", err)
	}
	return holds, nil
}

func (w writer) Occupancy(target reservationservice.SlotRequest) (int64, error) {
	const query = "SELECT COUNT(*) FROM bookings WHERE room_id = ? AND starts_at = ? AND status = 'confirmed'"
	var count int64
	err := w.tx.QueryRowContext(w.ctx, query, target.RoomID, target.Start.Unix()).Scan(&count)
	if err != nil {
		return 0, storageError("count confirmed seats", err)
	}
	return count, nil
}

func (w writer) FutureOccupancy(room reservationservice.RoomID, now time.Time) (_ []reservationservice.OccupiedSlot, err error) {
	const query = `
		SELECT starts_at, COUNT(*) FROM bookings WHERE room_id = ? AND starts_at > ? AND status = 'confirmed'
		GROUP BY starts_at ORDER BY starts_at`
	rows, err := w.tx.QueryContext(w.ctx, query, room, now.Unix())
	if err != nil {
		return nil, storageError("read room future occupancy", err)
	}
	defer closeRows(rows, &err)
	var slots []reservationservice.OccupiedSlot
	for rows.Next() {
		var seconds int64
		var slot reservationservice.OccupiedSlot
		if err := rows.Scan(&seconds, &slot.Count); err != nil {
			return nil, storageError("scan future occupancy", err)
		}
		slot.Start = time.Unix(seconds, 0).UTC()
		slots = append(slots, slot)
	}
	if err := rows.Err(); err != nil {
		return nil, storageError("iterate future occupancy", err)
	}
	return slots, nil
}
