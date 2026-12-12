package accounts

import (
	"context"
	"database/sql"
	"time"

	accountsservice "room-booking/services/accounts"
)

const selectFailureWindow = "SELECT COUNT(*), MIN(failed_at) FROM sign_in_failures WHERE email = ? AND failed_at > ?"

func (s *Store) FailureWindow(ctx context.Context, email accountsservice.Email, cutoff time.Time) (accountsservice.FailureWindow, error) {
	return scanWindow(s.db.QueryRowContext(ctx, selectFailureWindow, email, cutoff.Unix()))
}

func (w writer) FailureWindow(email accountsservice.Email, cutoff time.Time) (accountsservice.FailureWindow, error) {
	return scanWindow(w.tx.QueryRowContext(w.ctx, selectFailureWindow, email, cutoff.Unix()))
}

func scanWindow(row *sql.Row) (accountsservice.FailureWindow, error) {
	var window accountsservice.FailureWindow
	var oldest sql.NullInt64
	if err := row.Scan(&window.Count, &oldest); err != nil {
		return accountsservice.FailureWindow{}, storageError("read sign in failures", err)
	}
	if oldest.Valid {
		window.Oldest = time.Unix(oldest.Int64, 0)
	}
	return window, nil
}

func (w writer) DiscardExpiredFailures(cutoff time.Time) error {
	if _, err := w.tx.ExecContext(w.ctx, "DELETE FROM sign_in_failures WHERE failed_at <= ?", cutoff.Unix()); err != nil {
		return storageError("discard expired sign in failures", err)
	}
	return nil
}

func (w writer) AddFailure(email accountsservice.Email, now time.Time) error {
	if _, err := w.tx.ExecContext(w.ctx, "INSERT INTO sign_in_failures (email, failed_at) VALUES (?, ?)", email, now.Unix()); err != nil {
		return storageError("record sign in failure", err)
	}
	return nil
}
