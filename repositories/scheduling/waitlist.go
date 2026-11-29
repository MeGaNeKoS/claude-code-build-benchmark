package scheduling

import (
	"context"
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

func scanWaitlistEntryWithRoom(scanner rowScanner) (schedulingservice.WaitlistEntryWithRoom, error) {
	var id, roomID, accountID, slotStart, joinedAt int64
	var status, roomName string
	if err := scanner.Scan(&id, &roomID, &accountID, &slotStart, &status, &joinedAt, &roomName); err != nil {
		return schedulingservice.WaitlistEntryWithRoom{}, fmt.Errorf("scan waitlist entry: %w", err)
	}
	return schedulingservice.WaitlistEntryWithRoom{
		Entry: schedulingservice.WaitlistEntry{
			ID:        schedulingservice.WaitlistEntryID(id),
			RoomID:    schedulingservice.RoomID(roomID),
			AccountID: accountsservice.AccountID(accountID),
			SlotStart: schedulingservice.SlotStartFromStored(time.Unix(slotStart, 0)),
			Status:    schedulingservice.WaitlistStatus(status),
			JoinedAt:  time.Unix(joinedAt, 0).UTC(),
		},
		RoomName: schedulingservice.RoomName(roomName),
	}, nil
}
