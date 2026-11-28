package booking

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"roombooking/infrastructure/sqlite"
	"roombooking/services/booking"
)

var _ booking.Store = (*Store)(nil)

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store {
	return &Store{db: db}
}

type rowQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func storeError(err error) error {
	switch {
	case err == nil:
		return nil
	case sqlite.IsUniqueViolation(err):
		return booking.ErrRoomNameTaken
	case sqlite.IsBusy(err):
		return booking.ErrStorageBusy
	default:
		return fmt.Errorf("bookingrepo: %w", err)
	}
}

func rollbackUnlessCommitted(tx *sql.Tx, err *error) {
	if *err == nil {
		return
	}
	if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
		*err = errors.Join(*err, rollbackErr)
	}
}

func collectRows[T any](rows *sql.Rows, scanRow func(rowScanner) (T, error)) (items []T, err error) {
	defer func() {
		if closeErr := rows.Close(); err == nil && closeErr != nil {
			items, err = nil, storeError(closeErr)
		}
	}()
	for rows.Next() {
		item, scanErr := scanRow(rows)
		if scanErr != nil {
			return nil, storeError(scanErr)
		}
		items = append(items, item)
	}
	if err = rows.Err(); err != nil {
		return nil, storeError(err)
	}
	return items, nil
}
