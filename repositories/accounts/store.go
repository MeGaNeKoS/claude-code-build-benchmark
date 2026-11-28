package accounts

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"roombooking/infrastructure/sqlite"
	"roombooking/services/accounts"
)

var _ accounts.Store = (*Store)(nil)

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store {
	return &Store{db: db}
}

func storeError(err error) error {
	switch {
	case err == nil:
		return nil
	case sqlite.IsUniqueViolation(err):
		return accounts.ErrEmailTaken
	case sqlite.IsBusy(err):
		return accounts.ErrStorageBusy
	default:
		return fmt.Errorf("accounts store: %w", err)
	}
}

func rollbackUnlessCommitted(tx *sql.Tx, err *error) {
	if *err == nil {
		return
	}
	if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
		*err = errors.Join(*err, fmt.Errorf("accounts store: rollback: %w", rollbackErr))
	}
}

func closeRowsInto(rows *sql.Rows, err *error) {
	if closeErr := rows.Close(); closeErr != nil {
		*err = errors.Join(*err, fmt.Errorf("accounts store: close rows: %w", closeErr))
	}
}

func unixSecondsToTime(seconds int64) time.Time {
	return time.Unix(seconds, 0).UTC()
}
