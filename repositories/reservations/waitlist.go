package reservations

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"room-booking/services/accounts"
	reservationservice "room-booking/services/reservations"
)

const waitlistColumns = "SELECT id, room_id, account_id, starts_at FROM waitlist"

func (s *Store) OwnWaitlist(ctx context.Context, account accounts.ID, now time.Time) ([]reservationservice.WaitEntry, error) {
	const own = waitlistColumns + " WHERE account_id = ? AND starts_at > ? ORDER BY starts_at, id"
	return queryWaitlist(ctx, s.db, own, account, now.Unix())
}

func (w writer) SlotWaitlist(target reservationservice.SlotRequest) ([]reservationservice.WaitEntry, error) {
	const forSlot = waitlistColumns + " WHERE room_id = ? AND starts_at = ? ORDER BY id"
	return queryWaitlist(w.ctx, w.tx, forSlot, target.RoomID, target.Start.Unix())
}

func queryWaitlist(ctx context.Context, db roomQuery, query string, args ...any) (_ []reservationservice.WaitEntry, err error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, storageError("read waitlist", err)
	}
	defer closeRows(rows, &err)
	entries := make([]reservationservice.WaitEntry, 0)
	for rows.Next() {
		entry, err := scanWaitEntry(rows)
		if err != nil {
			return nil, storageError("scan waitlist", err)
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, storageError("iterate waitlist", err)
	}
	return entries, nil
}

func scanWaitEntry(row rowScanner) (reservationservice.WaitEntry, error) {
	var entry reservationservice.WaitEntry
	var start int64
	if err := row.Scan(&entry.ID, &entry.RoomID, &entry.AccountID, &start); err != nil {
		return reservationservice.WaitEntry{}, err
	}
	entry.Start = time.Unix(start, 0).UTC()
	return entry, nil
}

func (w writer) WaitEntry(id reservationservice.WaitlistID) (reservationservice.WaitEntry, error) {
	row := w.tx.QueryRowContext(w.ctx, waitlistColumns+" WHERE id = ?", id)
	entry, err := scanWaitEntry(row)
	if errors.Is(err, sql.ErrNoRows) {
		return reservationservice.WaitEntry{}, reservationservice.ErrNotFound
	}
	if err != nil {
		return reservationservice.WaitEntry{}, storageError("read waitlist entry", err)
	}
	return entry, nil
}

func (w writer) AddWaitEntry(entry reservationservice.WaitEntry) (reservationservice.WaitlistID, error) {
	const insert = `
		INSERT INTO waitlist (room_id, account_id, starts_at) VALUES (?, ?, ?)
		ON CONFLICT(room_id, starts_at, account_id) DO NOTHING RETURNING id`
	var id reservationservice.WaitlistID
	err := w.tx.QueryRowContext(w.ctx, insert, entry.RoomID, entry.AccountID, entry.Start.Unix()).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, reservationservice.ErrWaitlistAlreadyJoined
	}
	if err != nil {
		return 0, storageError("add waitlist entry", err)
	}
	return id, nil
}

func (w writer) WaitingStarts(room reservationservice.RoomID) (_ []time.Time, err error) {
	const query = "SELECT DISTINCT starts_at FROM waitlist WHERE room_id = ? ORDER BY starts_at"
	rows, err := w.tx.QueryContext(w.ctx, query, room)
	if err != nil {
		return nil, storageError("read queued slots", err)
	}
	defer closeRows(rows, &err)
	var starts []time.Time
	for rows.Next() {
		var start int64
		if err := rows.Scan(&start); err != nil {
			return nil, storageError("scan queued slot", err)
		}
		starts = append(starts, time.Unix(start, 0).UTC())
	}
	if err := rows.Err(); err != nil {
		return nil, storageError("iterate queued slots", err)
	}
	return starts, nil
}

func (w writer) RemoveWaitEntry(id reservationservice.WaitlistID) error {
	return w.removeWaitlist("id = ?", id)
}

func (w writer) RemoveSlotWaitlist(target reservationservice.SlotRequest) error {
	return w.removeWaitlist("room_id = ? AND starts_at = ?", target.RoomID, target.Start.Unix())
}

func (w writer) RemoveRoomWaitlist(room reservationservice.RoomID) error {
	return w.removeWaitlist("room_id = ?", room)
}

func (w writer) DiscardExpiredWaitlist(now time.Time) error {
	return w.removeWaitlist("starts_at <= ?", now.Unix())
}

func (w writer) removeWaitlist(predicate string, args ...any) error {
	if _, err := w.tx.ExecContext(w.ctx, "DELETE FROM waitlist WHERE "+predicate, args...); err != nil {
		return storageError("remove waitlist entries", err)
	}
	return nil
}
