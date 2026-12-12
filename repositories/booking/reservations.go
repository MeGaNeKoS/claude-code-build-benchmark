package booking

import (
	"database/sql"
	"errors"
	"room-booking/services/booking"
	"time"
)

func (s snapshot) Holds(request booking.Request, source int64) (bool, error) {
	var held bool
	err := s.tx.QueryRowContext(s.ctx, `SELECT EXISTS(SELECT 1 FROM bookings WHERE owner_id=? AND start=? AND status='confirmed' AND id<>?)`, request.OwnerID, request.Start.Unix(), source).Scan(&held)
	return held, err
}

func (s snapshot) Insert(item booking.Reservation) (int64, error) {
	var id int64
	err := s.tx.QueryRowContext(s.ctx, `INSERT INTO bookings(owner_id,room_id,start,created_ns,status) VALUES(?,?,?,?,?) RETURNING id`,
		item.OwnerID, item.RoomID, item.Start.Unix(), item.Created.UnixNano(), item.Status).Scan(&id)
	return id, err
}

type scanner interface{ Scan(...any) error }

const readReservation = "SELECT id,owner_id,room_id,start,created_ns,status,cancelled_ns FROM bookings "

func (s snapshot) Personal(page booking.Page) ([]booking.Reservation, error) {
	rows, err := s.tx.QueryContext(s.ctx, readReservation+"WHERE owner_id=? AND id>? ORDER BY id LIMIT ?", page.OwnerID, page.After, page.Limit)
	if err != nil {
		return nil, err
	}
	return collect(rows, func(row *sql.Rows) (booking.Reservation, error) { return scanReservation(row) })
}

func (s snapshot) Owned(key booking.Ownership) (booking.Reservation, error) {
	return scanReservation(s.tx.QueryRowContext(s.ctx, readReservation+"WHERE id=? AND owner_id=?", key.ID, key.OwnerID))
}

func scanReservation(row scanner) (booking.Reservation, error) {
	var item booking.Reservation
	var start, created int64
	var cancelled sql.NullInt64
	err := row.Scan(&item.ID, &item.OwnerID, &item.RoomID, &start, &created, &item.Status, &cancelled)
	if errors.Is(err, sql.ErrNoRows) {
		return item, booking.ErrNotFound
	}
	if err != nil {
		return item, err
	}
	item.Start = time.Unix(start, 0).UTC()
	item.Created = time.Unix(0, created).UTC()
	if cancelled.Valid {
		date := time.Unix(0, cancelled.Int64).UTC()
		item.CancelledAt = &date
	}
	return item, nil
}
