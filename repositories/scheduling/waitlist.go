package scheduling

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/scheduling"
)

const isWaitingSQL = `SELECT EXISTS (
SELECT 1 FROM waitlist_entries
WHERE account_id = ? AND room_id = ? AND slot_start = ? AND status = 'waiting')`

const insertWaitlistEntrySQL = `INSERT INTO waitlist_entries (room_id, account_id, slot_start, status, created_at, ended_at)
VALUES (?, ?, ?, 'waiting', ?, NULL)
ON CONFLICT DO NOTHING
RETURNING id`

const waitingEntriesOfAccountSQL = `SELECT waitlist_entries.id, waitlist_entries.room_id, rooms.name, waitlist_entries.account_id,
waitlist_entries.slot_start, waitlist_entries.status, waitlist_entries.created_at
FROM waitlist_entries
JOIN rooms ON rooms.id = waitlist_entries.room_id
WHERE waitlist_entries.account_id = ? AND waitlist_entries.status = 'waiting' AND waitlist_entries.slot_start > ?
ORDER BY waitlist_entries.slot_start, waitlist_entries.id`

func (s *Store) WaitingEntriesOfAccountStartingAfter(ctx context.Context, account accounts.AccountID, startsAfter time.Time) (entries []scheduling.WaitlistEntry, err error) {
	rows, err := s.db.QueryContext(ctx, waitingEntriesOfAccountSQL, int64(account), startsAfter.Unix())
	if err != nil {
		return nil, err
	}
	defer closeRows(rows, &err)
	entries = []scheduling.WaitlistEntry{}
	for rows.Next() {
		entry, scanErr := scanWaitlistEntry(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		entries = append(entries, entry)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

func scanWaitlistEntry(row rowScanner) (scheduling.WaitlistEntry, error) {
	var id, roomID, accountID, slotStart, createdAt int64
	var roomName, status string
	if err := row.Scan(&id, &roomID, &roomName, &accountID, &slotStart, &status, &createdAt); err != nil {
		return scheduling.WaitlistEntry{}, err
	}
	return scheduling.WaitlistEntry{
		ID:        scheduling.WaitlistEntryID(id),
		RoomID:    scheduling.RoomID(roomID),
		RoomName:  scheduling.RoomName(roomName),
		AccountID: accounts.AccountID(accountID),
		Slot:      scheduling.StoredSlotStart(time.Unix(slotStart, 0)),
		Status:    scheduling.WaitlistStatus(status),
		CreatedAt: time.Unix(createdAt, 0).UTC(),
	}, nil
}

const firstWaitingEntrySQL = `SELECT waitlist_entries.id, waitlist_entries.room_id, rooms.name, waitlist_entries.account_id,
waitlist_entries.slot_start, waitlist_entries.status, waitlist_entries.created_at
FROM waitlist_entries
JOIN rooms ON rooms.id = waitlist_entries.room_id
WHERE waitlist_entries.room_id = ? AND waitlist_entries.slot_start = ? AND waitlist_entries.status = 'waiting'
ORDER BY waitlist_entries.created_at, waitlist_entries.id
LIMIT 1`

const saveWaitlistEndSQL = `UPDATE waitlist_entries SET status = ?, ended_at = ?
WHERE id = ? AND status = 'waiting'`

const expireStartedWaitingSQL = `UPDATE waitlist_entries SET status = ?, ended_at = ?
WHERE status = ? AND slot_start <= ?`

func (s *Store) ExpireWaitingStartedBy(ctx context.Context, startedBy, endedAt time.Time) (int64, error) {
	result, err := s.db.ExecContext(ctx, expireStartedWaitingSQL,
		string(scheduling.WaitlistExpired), endedAt.UTC().Unix(), string(scheduling.WaitlistWaiting), startedBy.UTC().Unix(),
	)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (t writeTx) FirstWaitingEntry(ctx context.Context, room scheduling.RoomID, slot scheduling.SlotStart) (scheduling.WaitlistEntry, bool, error) {
	entry, err := scanWaitlistEntry(t.tx.QueryRowContext(ctx, firstWaitingEntrySQL, int64(room), slot.Time().Unix()))
	if errors.Is(err, sql.ErrNoRows) {
		return scheduling.WaitlistEntry{}, false, nil
	}
	if err != nil {
		return scheduling.WaitlistEntry{}, false, err
	}
	return entry, true, nil
}

func (t writeTx) SaveWaitlistEnd(ctx context.Context, entry scheduling.WaitlistEntry) error {
	result, err := t.tx.ExecContext(ctx, saveWaitlistEndSQL, string(entry.Status), entry.EndedAt.UTC().Unix(), int64(entry.ID))
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return scheduling.ErrWaitlistTransition
	}
	return nil
}

const futureWaitingSlotsSQL = `SELECT DISTINCT slot_start FROM waitlist_entries
WHERE room_id = ? AND status = 'waiting' AND slot_start > ?
ORDER BY slot_start`

func (t writeTx) FutureWaitingSlots(ctx context.Context, room scheduling.RoomID, startsAfter time.Time) (slots []scheduling.SlotStart, err error) {
	rows, err := t.tx.QueryContext(ctx, futureWaitingSlotsSQL, int64(room), startsAfter.UTC().Unix())
	if err != nil {
		return nil, err
	}
	defer closeRows(rows, &err)
	slots = []scheduling.SlotStart{}
	for rows.Next() {
		var slotStart int64
		if err = rows.Scan(&slotStart); err != nil {
			return nil, err
		}
		slots = append(slots, scheduling.StoredSlotStart(time.Unix(slotStart, 0)))
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return slots, nil
}

func (t writeTx) IsWaiting(ctx context.Context, account accounts.AccountID, room scheduling.RoomID, slot scheduling.SlotStart) (bool, error) {
	var waiting bool
	err := t.tx.QueryRowContext(ctx, isWaitingSQL, int64(account), int64(room), slot.Time().Unix()).Scan(&waiting)
	return waiting, err
}

func (t writeTx) InsertWaitlistEntry(ctx context.Context, entry scheduling.NewWaitlistEntry) (scheduling.WaitlistEntry, error) {
	var id int64
	err := t.tx.QueryRowContext(ctx, insertWaitlistEntrySQL,
		int64(entry.RoomID), int64(entry.AccountID), entry.Slot.Time().Unix(), entry.CreatedAt.UTC().Unix(),
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return scheduling.WaitlistEntry{}, scheduling.ErrAlreadyWaiting
	}
	if err != nil {
		return scheduling.WaitlistEntry{}, err
	}
	return scheduling.WaitlistEntry{
		ID:        scheduling.WaitlistEntryID(id),
		RoomID:    entry.RoomID,
		AccountID: entry.AccountID,
		Slot:      entry.Slot,
		Status:    scheduling.WaitlistWaiting,
		CreatedAt: entry.CreatedAt,
	}, nil
}
