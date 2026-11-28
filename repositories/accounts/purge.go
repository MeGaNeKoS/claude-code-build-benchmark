package accounts

import (
	"context"
	"database/sql"
	"time"

	"roombooking/services/accounts"
)

func (s *Store) PurgeStale(ctx context.Context, cutoffs accounts.PurgeCutoffs) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return storeError(err)
	}
	defer rollbackUnlessCommitted(tx, &err)
	if err = deleteSessionsExpiredBy(ctx, tx, cutoffs.SessionsExpiredBy); err != nil {
		return err
	}
	if err = deleteFailuresAtOrBefore(ctx, tx, cutoffs.FailuresAtOrBefore); err != nil {
		return err
	}
	return storeError(tx.Commit())
}

func deleteSessionsExpiredBy(ctx context.Context, tx *sql.Tx, at time.Time) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= ?`, at.Unix())
	return storeError(err)
}

func deleteFailuresAtOrBefore(ctx context.Context, tx *sql.Tx, at time.Time) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM sign_in_failures WHERE failed_at <= ?`, at.Unix())
	return storeError(err)
}
