package booking

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"roombooking/infrastructure/sqlite"
	"roombooking/services/accounts"
	"roombooking/services/booking"
)

const (
	waitingEntryColumns = `id, room_id, account_id, start_at, joined_at, ended_at, state`

	insertWaitingEntryQuery = `INSERT INTO waiting_entries (` + waitingEntryColumns + `) VALUES (?, ?, ?, ?, ?, ?, ?)`

	waitingForSlotQuery = `SELECT COUNT(*) FROM waiting_entries WHERE account_id = ? AND room_id = ? AND start_at = ? AND state = 'waiting'`

	waitingEntryByIDQuery = `SELECT ` + waitingEntryColumns + ` FROM waiting_entries WHERE id = ?`

	updateWaitingEntryStateQuery = `UPDATE waiting_entries SET state = ?, ended_at = ? WHERE id = ?`

	holderWaitingEntriesQuery = `SELECT ` + waitingEntryColumns + ` FROM waiting_entries
			WHERE account_id = ? AND start_at = ? AND state = 'waiting'
			ORDER BY joined_at, id`

	roomWaitingEntriesQuery = `SELECT ` + waitingEntryColumns + ` FROM waiting_entries
			WHERE room_id = ? AND state = 'waiting'
			ORDER BY joined_at, id`

	waitingEntryListingsQuery = `SELECT e.id, e.room_id, e.account_id, e.start_at, e.joined_at, e.ended_at, e.state, r.name
		FROM waiting_entries e JOIN rooms r ON r.id = e.room_id
		WHERE e.account_id = ? AND e.start_at >= ? AND e.start_at < ?
		ORDER BY e.start_at, e.joined_at`
)

func (s *Store) JoinWaitlist(ctx context.Context, join booking.EntryJoin) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return storeError(err)
	}
	defer rollbackUnlessCommitted(tx, &err)
	view, err := loadJoinView(ctx, tx, join.Entry)
	if err != nil {
		return err
	}
	if err = join.Decide(view); err != nil {
		return err
	}
	if err = insertWaitingEntry(ctx, tx, join.Entry); err != nil {
		return err
	}
	return storeError(tx.Commit())
}

func (s *Store) WithdrawEntry(ctx context.Context, withdraw booking.EntryWithdraw) (withdrawn booking.WaitingEntry, err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return booking.WaitingEntry{}, storeError(err)
	}
	defer rollbackUnlessCommitted(tx, &err)
	current, err := entryByID(ctx, tx, withdraw.ID)
	if err != nil {
		return booking.WaitingEntry{}, err
	}
	withdrawn, err = withdraw.Decide(current)
	if err != nil {
		return booking.WaitingEntry{}, err
	}
	if err = updateWaitingEntryState(ctx, tx, withdrawn); err != nil {
		return booking.WaitingEntry{}, err
	}
	return withdrawn, storeError(tx.Commit())
}

func (s *Store) EntriesOf(ctx context.Context, account accounts.AccountID, from, to time.Time) ([]booking.EntryListing, error) {
	rows, err := s.db.QueryContext(ctx, waitingEntryListingsQuery, string(account), from.Unix(), to.Unix())
	if err != nil {
		return nil, storeError(err)
	}
	return collectRows(rows, scanWaitingEntryListing)
}

func loadJoinView(ctx context.Context, tx *sql.Tx, entry booking.WaitingEntry) (booking.JoinView, error) {
	slot, err := loadSlotView(ctx, tx, booking.Booking{Account: entry.Account, RoomID: entry.RoomID, Start: entry.Start})
	if err != nil {
		return booking.JoinView{}, err
	}
	waiting, err := countRows(ctx, tx, waitingForSlotQuery, string(entry.Account), string(entry.RoomID), entry.Start.Unix())
	if err != nil {
		return booking.JoinView{}, err
	}
	return booking.JoinView{Slot: slot, AlreadyWaiting: waiting > 0}, nil
}

func insertWaitingEntry(ctx context.Context, tx *sql.Tx, entry booking.WaitingEntry) error {
	_, err := tx.ExecContext(ctx, insertWaitingEntryQuery,
		string(entry.ID), string(entry.RoomID), string(entry.Account), entry.Start.Unix(),
		entry.JoinedAt.Unix(), nullableSeconds(entry.EndedAt), string(entry.State))
	return waitingEntryWriteError(err)
}

func waitingEntryWriteError(err error) error {
	if sqlite.IsUniqueViolation(err) {
		return booking.ErrAlreadyWaiting
	}
	return storeError(err)
}

func entryByID(ctx context.Context, querier rowQuerier, id booking.EntryID) (booking.WaitingEntry, error) {
	found, err := scanWaitingEntry(querier.QueryRowContext(ctx, waitingEntryByIDQuery, string(id)))
	if errors.Is(err, sql.ErrNoRows) {
		return booking.WaitingEntry{}, booking.ErrEntryNotFound
	}
	if err != nil {
		return booking.WaitingEntry{}, storeError(err)
	}
	return found, nil
}

func updateWaitingEntryState(ctx context.Context, tx *sql.Tx, entry booking.WaitingEntry) error {
	result, err := tx.ExecContext(ctx, updateWaitingEntryStateQuery, string(entry.State), nullableSeconds(entry.EndedAt), string(entry.ID))
	if err != nil {
		return storeError(err)
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return storeError(err)
	}
	if updated == 0 {
		return booking.ErrEntryNotFound
	}
	return nil
}

func endEntries(ctx context.Context, tx *sql.Tx, entries []booking.WaitingEntry) error {
	for _, entry := range entries {
		if err := updateWaitingEntryState(ctx, tx, entry); err != nil {
			return err
		}
	}
	return nil
}

func holderWaitingEntries(ctx context.Context, tx *sql.Tx, account accounts.AccountID, start time.Time) ([]booking.WaitingEntry, error) {
	rows, err := tx.QueryContext(ctx, holderWaitingEntriesQuery, string(account), start.Unix())
	if err != nil {
		return nil, storeError(err)
	}
	return collectRows(rows, scanWaitingEntry)
}

func roomWaitingEntries(ctx context.Context, tx *sql.Tx, room booking.RoomID) ([]booking.WaitingEntry, error) {
	rows, err := tx.QueryContext(ctx, roomWaitingEntriesQuery, string(room))
	if err != nil {
		return nil, storeError(err)
	}
	return collectRows(rows, scanWaitingEntry)
}

type waitingEntryRow struct {
	id, roomID, accountID, state string
	startSeconds, joinedSeconds  int64
	endedSeconds                 sql.NullInt64
	roomName                     string
}

func (row *waitingEntryRow) entryDestinations() []any {
	return []any{&row.id, &row.roomID, &row.accountID, &row.startSeconds, &row.joinedSeconds, &row.endedSeconds, &row.state}
}

func (row waitingEntryRow) entry() booking.WaitingEntry {
	return booking.WaitingEntry{
		ID:       booking.EntryID(row.id),
		Account:  accounts.AccountID(row.accountID),
		RoomID:   booking.RoomID(row.roomID),
		Start:    time.Unix(row.startSeconds, 0).UTC(),
		State:    booking.EntryState(row.state),
		JoinedAt: time.Unix(row.joinedSeconds, 0).UTC(),
		EndedAt:  nullableInstant(row.endedSeconds),
	}
}

func scanWaitingEntry(scanner rowScanner) (booking.WaitingEntry, error) {
	var row waitingEntryRow
	if err := scanner.Scan(row.entryDestinations()...); err != nil {
		return booking.WaitingEntry{}, err
	}
	return row.entry(), nil
}

func scanWaitingEntryListing(scanner rowScanner) (booking.EntryListing, error) {
	var row waitingEntryRow
	if err := scanner.Scan(append(row.entryDestinations(), &row.roomName)...); err != nil {
		return booking.EntryListing{}, err
	}
	return booking.EntryListing{Entry: row.entry(), RoomName: row.roomName}, nil
}
