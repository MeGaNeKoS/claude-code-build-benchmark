package scheduling

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	accountsservice "roombooking/services/accounts"
	schedulingservice "roombooking/services/scheduling"
)

const insertWaitlistEntrySQL = `INSERT INTO waitlist_entries (room_id, account_id, slot_start, status, joined_at)
VALUES (?, ?, ?, ?, ?)
RETURNING id`

const waitingEntriesOfAccountSQL = `SELECT e.id, e.room_id, e.account_id, e.slot_start, e.status, e.joined_at, r.name
FROM waitlist_entries e
JOIN rooms r ON r.id = e.room_id
WHERE e.account_id = ? AND e.status = ? AND e.slot_start > ?
ORDER BY e.slot_start, e.id`

func (t *transaction) InsertWaitlistEntry(ctx context.Context, entry schedulingservice.NewWaitlistEntry) (schedulingservice.WaitlistEntry, error) {
	var id int64
	err := t.tx.QueryRowContext(ctx, insertWaitlistEntrySQL,
		int64(entry.RoomID),
		int64(entry.AccountID),
		entry.SlotStart.Time().Unix(),
		string(schedulingservice.WaitlistWaiting),
		entry.JoinedAt.UTC().Unix(),
	).Scan(&id)
	if isUniqueViolation(err) {
		return schedulingservice.WaitlistEntry{}, schedulingservice.ErrAlreadyWaiting
	}
	if err != nil {
		return schedulingservice.WaitlistEntry{}, fmt.Errorf("insert waitlist entry: %w", err)
	}
	return schedulingservice.WaitlistEntry{
		ID:        schedulingservice.WaitlistEntryID(id),
		RoomID:    entry.RoomID,
		AccountID: entry.AccountID,
		SlotStart: entry.SlotStart,
		Status:    schedulingservice.WaitlistWaiting,
		JoinedAt:  entry.JoinedAt.UTC(),
	}, nil
}

func (t *transaction) WaitingEntriesOfAccount(ctx context.Context, account accountsservice.AccountID, slotStartAfter time.Time) (entries []schedulingservice.WaitlistEntryWithRoom, err error) {
	rows, err := t.tx.QueryContext(ctx, waitingEntriesOfAccountSQL,
		int64(account),
		string(schedulingservice.WaitlistWaiting),
		slotStartAfter.UTC().Unix(),
	)
	if err != nil {
		return nil, fmt.Errorf("list waitlist entries: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()

	for rows.Next() {
		entry, err := scanWaitlistEntryWithRoom(rows)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read waitlist entries: %w", err)
	}
	return entries, nil
}

const earliestWaitingEntrySQL = `SELECT id, room_id, account_id, slot_start, status, joined_at FROM waitlist_entries
WHERE room_id = ? AND slot_start = ? AND status = ?
ORDER BY joined_at, id
LIMIT 1`

const saveWaitlistStatusSQL = `UPDATE waitlist_entries SET status = ?
WHERE id = ? AND status = ?`

func (t *transaction) EarliestWaitingEntry(ctx context.Context, room schedulingservice.RoomID, slot schedulingservice.SlotStart) (schedulingservice.WaitlistEntry, bool, error) {
	entry, err := scanWaitlistEntry(t.tx.QueryRowContext(ctx, earliestWaitingEntrySQL,
		int64(room),
		slot.Time().Unix(),
		string(schedulingservice.WaitlistWaiting),
	))
	if errors.Is(err, sql.ErrNoRows) {
		return schedulingservice.WaitlistEntry{}, false, nil
	}
	if err != nil {
		return schedulingservice.WaitlistEntry{}, false, fmt.Errorf("find earliest waiting entry: %w", err)
	}
	return entry, true, nil
}

func (t *transaction) SaveWaitlistStatus(ctx context.Context, entry schedulingservice.WaitlistEntry) error {
	result, err := t.tx.ExecContext(ctx, saveWaitlistStatusSQL,
		string(entry.Status),
		int64(entry.ID),
		string(schedulingservice.WaitlistWaiting),
	)
	if err != nil {
		return fmt.Errorf("save waitlist status: %w", err)
	}
	rowsChanged, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count saved waitlist entries: %w", err)
	}
	if rowsChanged != 1 {
		return fmt.Errorf("save status of waitlist entry %d changed %d rows, want 1", entry.ID, rowsChanged)
	}
	return nil
}

const waitedSlotStartsOfRoomSQL = `SELECT DISTINCT slot_start FROM waitlist_entries
WHERE room_id = ? AND status = ? AND slot_start > ?
ORDER BY slot_start`

func (t *transaction) WaitedSlotStartsOfRoom(ctx context.Context, room schedulingservice.RoomID, now time.Time) (slots []schedulingservice.SlotStart, err error) {
	rows, err := t.tx.QueryContext(ctx, waitedSlotStartsOfRoomSQL,
		int64(room),
		string(schedulingservice.WaitlistWaiting),
		now.UTC().Unix(),
	)
	if err != nil {
		return nil, fmt.Errorf("list waited slots: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()

	for rows.Next() {
		var slotStart int64
		if err := rows.Scan(&slotStart); err != nil {
			return nil, fmt.Errorf("scan waited slot: %w", err)
		}
		slots = append(slots, schedulingservice.SlotStartFromStored(time.Unix(slotStart, 0)))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read waited slots: %w", err)
	}
	return slots, nil
}

func scanWaitlistEntry(scanner rowScanner) (schedulingservice.WaitlistEntry, error) {
	var id, roomID, accountID, slotStart, joinedAt int64
	var status string
	if err := scanner.Scan(&id, &roomID, &accountID, &slotStart, &status, &joinedAt); err != nil {
		return schedulingservice.WaitlistEntry{}, fmt.Errorf("scan waitlist entry: %w", err)
	}
	return waitlistEntryFrom(id, roomID, accountID, slotStart, status, joinedAt), nil
}

func scanWaitlistEntryWithRoom(scanner rowScanner) (schedulingservice.WaitlistEntryWithRoom, error) {
	var id, roomID, accountID, slotStart, joinedAt int64
	var status, roomName string
	if err := scanner.Scan(&id, &roomID, &accountID, &slotStart, &status, &joinedAt, &roomName); err != nil {
		return schedulingservice.WaitlistEntryWithRoom{}, fmt.Errorf("scan waitlist entry: %w", err)
	}
	return schedulingservice.WaitlistEntryWithRoom{
		Entry:    waitlistEntryFrom(id, roomID, accountID, slotStart, status, joinedAt),
		RoomName: schedulingservice.RoomName(roomName),
	}, nil
}

func waitlistEntryFrom(id, roomID, accountID, slotStart int64, status string, joinedAt int64) schedulingservice.WaitlistEntry {
	return schedulingservice.WaitlistEntry{
		ID:        schedulingservice.WaitlistEntryID(id),
		RoomID:    schedulingservice.RoomID(roomID),
		AccountID: accountsservice.AccountID(accountID),
		SlotStart: schedulingservice.SlotStartFromStored(time.Unix(slotStart, 0)),
		Status:    schedulingservice.WaitlistStatus(status),
		JoinedAt:  time.Unix(joinedAt, 0).UTC(),
	}
}
