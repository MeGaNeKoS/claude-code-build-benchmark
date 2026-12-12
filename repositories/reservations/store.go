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
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			err = errors.Join(err, storageError("roll back reservation write", rollbackErr))
		}
	}()
	if err := operation(writer{ctx: ctx, tx: tx}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return storageError("commit reservation write", err)
	}
	return nil
}

func storageError(operation string, err error) error {
	if sqlite.IsBusy(err) {
		return reservationservice.ErrStorageUnavailable
	}
	return fmt.Errorf("%s: %w", operation, err)
}
