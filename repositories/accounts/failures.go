package accounts

import (
	"context"
	"database/sql"
	"time"

	"roombooking/services/accounts"
)

func (s *Store) RecordSignInAttempt(ctx context.Context, attempt accounts.SignInAttempt) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return storeError(err)
	}
	defer rollbackUnlessCommitted(tx, &err)

	failures, err := failuresSince(ctx, tx, attempt.Email, attempt.Since)
	if err != nil {
		return err
	}
	if err = attempt.Allow(failures); err != nil {
		return err
	}
	if err = insertFailure(ctx, tx, attempt.Email, attempt.At); err != nil {
		return err
	}
	return storeError(tx.Commit())
}

func (s *Store) ClearSignInFailures(ctx context.Context, email accounts.Email) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sign_in_failures WHERE email = ?`, string(email))
	return storeError(err)
}

func failuresSince(ctx context.Context, tx *sql.Tx, email accounts.Email, since time.Time) (failures []time.Time, err error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT failed_at FROM sign_in_failures WHERE email = ? AND failed_at >= ? ORDER BY failed_at`,
		string(email), since.Unix())
	if err != nil {
		return nil, storeError(err)
	}
	defer closeRowsInto(rows, &err)
	for rows.Next() {
		var failedAt int64
		if err := rows.Scan(&failedAt); err != nil {
			return nil, storeError(err)
		}
		failures = append(failures, unixSecondsToTime(failedAt))
	}
	if err := rows.Err(); err != nil {
		return nil, storeError(err)
	}
	return failures, nil
}

func insertFailure(ctx context.Context, tx *sql.Tx, email accounts.Email, at time.Time) error {
	_, err := tx.ExecContext(ctx,
		`INSERT INTO sign_in_failures (email, failed_at) VALUES (?, ?)`, string(email), at.Unix())
	return storeError(err)
}
