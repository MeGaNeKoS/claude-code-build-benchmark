package booking

import (
	"context"
	"database/sql"
	"time"

	"roombooking/services/booking"
)

const waitingEntriesStartedByQuery = `SELECT ` + waitingEntryColumns + ` FROM waiting_entries
		WHERE state = 'waiting' AND start_at <= ?
		ORDER BY joined_at, id`

func (s *Store) ExpireEntries(ctx context.Context, expiry booking.EntryExpiry) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return storeError(err)
	}
	defer rollbackUnlessCommitted(tx, &err)
	started, err := waitingEntriesStartedBy(ctx, tx, expiry.StartedBy)
	if err != nil {
		return err
	}
	expired, err := expiry.Decide(started)
	if err != nil {
		return err
	}
	if err = endEntries(ctx, tx, expired); err != nil {
		return err
	}
	return storeError(tx.Commit())
}

func waitingEntriesStartedBy(ctx context.Context, tx *sql.Tx, at time.Time) ([]booking.WaitingEntry, error) {
	rows, err := tx.QueryContext(ctx, waitingEntriesStartedByQuery, at.Unix())
	if err != nil {
		return nil, storeError(err)
	}
	return collectRows(rows, scanWaitingEntry)
}
