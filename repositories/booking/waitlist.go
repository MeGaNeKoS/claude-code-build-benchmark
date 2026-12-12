package booking

import (
	"database/sql"
	"errors"
	"room-booking/services/booking"
	"time"
)

func (s snapshot) Waits(page booking.Page, now time.Time) ([]booking.Entry, error) {
	rows, err := s.tx.QueryContext(s.ctx, `SELECT id,room_id,start FROM waitlist
 WHERE owner_id=? AND id>? AND start>? ORDER BY id LIMIT ?`, page.OwnerID, page.After, now.Unix(), page.Limit)
	if err != nil {
		return nil, err
	}
	return collect(rows, func(row *sql.Rows) (booking.Entry, error) {
		var entry booking.Entry
		var start int64
		err := row.Scan(&entry.ID, &entry.RoomID, &start)
		entry.Start = time.Unix(start, 0)
		entry.OwnerID = page.OwnerID
		return entry, err
	})
}

func (s snapshot) Enqueue(request booking.Request) (int64, error) {
	var id int64
	err := s.tx.QueryRowContext(s.ctx, `INSERT INTO waitlist(owner_id,room_id,start) VALUES(?,?,?)
 ON CONFLICT(owner_id,room_id,start) DO NOTHING RETURNING id`, request.OwnerID, request.RoomID, request.Start.Unix()).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, booking.ErrDuplicateWait
	}
	return id, err
}

func (s snapshot) Expire(now time.Time) error {
	_, err := s.tx.ExecContext(s.ctx, "DELETE FROM waitlist WHERE start<=?", now.Unix())
	return err
}

func (s snapshot) Remove(key booking.Ownership, now time.Time) error {
	var id int64
	err := s.tx.QueryRowContext(s.ctx, "DELETE FROM waitlist WHERE id=? AND owner_id=? AND start>? RETURNING id", key.ID, key.OwnerID, now.Unix()).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return booking.ErrNotFound
	}
	return err
}

func (s snapshot) QueuedStarts(id int64) ([]time.Time, error) {
	rows, err := s.tx.QueryContext(s.ctx, "SELECT DISTINCT start FROM waitlist WHERE room_id=? ORDER BY start", id)
	if err != nil {
		return nil, err
	}
	return collect(rows, func(row *sql.Rows) (time.Time, error) {
		var start int64
		err := row.Scan(&start)
		return time.Unix(start, 0), err
	})
}

func (s snapshot) DropQueue(slot booking.Slot) error {
	_, err := s.tx.ExecContext(s.ctx, "DELETE FROM waitlist WHERE room_id=? AND start=?", slot.RoomID, slot.Start.Unix())
	return err
}

func (s snapshot) Pop(slot booking.Slot) (int64, error) {
	var owner int64
	err := s.tx.QueryRowContext(s.ctx, `DELETE FROM waitlist WHERE id=(
 SELECT id FROM waitlist WHERE room_id=? AND start=? ORDER BY id LIMIT 1) RETURNING owner_id`, slot.RoomID, slot.Start.Unix()).Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return owner, err
}
