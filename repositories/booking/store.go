package booking

import (
	"context"
	"database/sql"
	"errors"
	"room-booking/infrastructure/database"
	"room-booking/services/booking"
)

type Store struct{ Pools *database.Pools }

type snapshot struct {
	ctx context.Context
	tx  *sql.Tx
}

func (s Store) View(ctx context.Context, work func(booking.Reader) error) (err error) {
	tx, err := s.Pools.Reader.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return err
	}
	defer func() {
		if rollback := tx.Rollback(); rollback != nil && !errors.Is(rollback, sql.ErrTxDone) {
			err = errors.Join(err, rollback)
		}
	}()
	if err = work(snapshot{ctx, tx}); err != nil {
		return err
	}
	return tx.Commit()
}

func (s Store) Change(ctx context.Context, work func(booking.Writer) error) error {
	return s.Pools.Write(ctx, func(tx *sql.Tx) error { return work(snapshot{ctx, tx}) })
}

func collect[T any](rows *sql.Rows, scan func(*sql.Rows) (T, error)) (items []T, err error) {
	defer func() { err = errors.Join(err, rows.Close()) }()
	items = []T{}
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
