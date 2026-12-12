package reservations

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"room-booking/infrastructure/sqlite"
	reservationservice "room-booking/services/reservations"
)

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store {
	return &Store{db: db}
}

type writer struct {
	ctx context.Context
	tx  *sql.Tx
}

func (s *Store) Write(ctx context.Context, operation func(reservationservice.Writer) error) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return storageError("begin reservation write", err)
	}
	defer rollback(tx, &err)
	if err := operation(writer{ctx: ctx, tx: tx}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return storageError("commit reservation write", err)
	}
	return nil
}

func rollback(tx *sql.Tx, failure *error) {
	if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
		*failure = errors.Join(*failure, storageError("roll back reservation transaction", err))
	}
}

func closeRows(rows *sql.Rows, failure *error) {
	if err := rows.Close(); err != nil {
		*failure = errors.Join(*failure, storageError("close reservation rows", err))
	}
}

func storageError(operation string, err error) error {
	if sqlite.IsBusy(err) {
		return reservationservice.ErrStorageUnavailable
	}
	return fmt.Errorf("%s: %w", operation, err)
}
