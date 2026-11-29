package accountsrepo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"roombooking/services/accounts"
)

const (
	recentSignInFailuresQuery = `SELECT failed_at FROM sign_in_failures WHERE email = ? AND failed_at > ? ORDER BY failed_at`
	insertSignInFailureQuery  = `INSERT INTO sign_in_failures (email, failed_at) VALUES (?, ?)`
	pruneSignInFailuresQuery  = `DELETE FROM sign_in_failures WHERE email = ? AND failed_at <= ?`
	clearSignInFailuresQuery  = `DELETE FROM sign_in_failures WHERE email = ?`
)

func (s *Store) RecentSignInFailures(ctx context.Context, key string, since time.Time) (failures []time.Time, err error) {
	rows, err := s.db.QueryContext(ctx, recentSignInFailuresQuery, key, since.Unix())
	if err != nil {
		return nil, fmt.Errorf("read sign in failures: %w", err)
	}
	defer func() {
		err = errors.Join(err, rows.Close())
	}()
	return scanFailures(rows)
}

func scanFailures(rows *sql.Rows) ([]time.Time, error) {
	var failures []time.Time
	for rows.Next() {
		var failedAt int64
		if err := rows.Scan(&failedAt); err != nil {
			return nil, fmt.Errorf("scan sign in failure: %w", err)
		}
		failures = append(failures, time.Unix(failedAt, 0))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sign in failures: %w", err)
	}
	return failures, nil
}

func (s *Store) RecordSignInFailure(ctx context.Context, key string, at time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin sign in failure: %w", err)
	}
	if err := insertAndPruneFailure(ctx, tx, key, at); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit sign in failure: %w", err)
	}
	return nil
}

func insertAndPruneFailure(ctx context.Context, tx *sql.Tx, key string, at time.Time) error {
	cutoff := at.Add(-accounts.ThrottleWindow).Unix()
	if _, err := tx.ExecContext(ctx, pruneSignInFailuresQuery, key, cutoff); err != nil {
		return fmt.Errorf("prune sign in failures: %w", err)
	}
	if _, err := tx.ExecContext(ctx, insertSignInFailureQuery, key, at.Unix()); err != nil {
		return fmt.Errorf("insert sign in failure: %w", err)
	}
	return nil
}

func (s *Store) ClearSignInFailures(ctx context.Context, key string) error {
	if _, err := s.db.ExecContext(ctx, clearSignInFailuresQuery, key); err != nil {
		return fmt.Errorf("clear sign in failures: %w", err)
	}
	return nil
}
