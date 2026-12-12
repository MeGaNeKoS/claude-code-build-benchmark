package accounts

import (
	"context"
	"database/sql"
	"errors"
	"room-booking/services/accounts"
	"time"
)

func (s Store) Account(ctx context.Context, email accounts.Email) (*accounts.Record, error) {
	return record(s.Pools.Reader.QueryRowContext(ctx, "SELECT id,email,role,salt,digest,iterations FROM accounts WHERE email=?", email))
}

func (s Store) Failures(ctx context.Context, email accounts.Email, after time.Time) (accounts.Failures, error) {
	var failures accounts.Failures
	var oldest int64
	err := s.Pools.Reader.QueryRowContext(ctx, `SELECT COUNT(*),COALESCE(MIN(failed_ns),0) FROM sign_in_failures WHERE email=? AND failed_ns>?`, email, after.UnixNano()).Scan(&failures.Count, &oldest)
	failures.Oldest = time.Unix(0, oldest)
	return failures, err
}

func (s Store) Prune(ctx context.Context, cutoffs accounts.Cutoffs) error {
	return s.Pools.Write(ctx, func(tx *sql.Tx) error { return prune(ctx, tx, cutoffs) })
}

func prune(ctx context.Context, tx *sql.Tx, cutoffs accounts.Cutoffs) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE expires_ns<=?", cutoffs.Now.UnixNano()); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, "DELETE FROM sign_in_failures WHERE failed_ns<=?", cutoffs.Failure.UnixNano())
	return err
}

func (s Store) RecordFailure(ctx context.Context, email accounts.Email, cutoffs accounts.Cutoffs) error {
	return s.Pools.Write(ctx, func(tx *sql.Tx) error {
		if err := prune(ctx, tx, cutoffs); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO sign_in_failures(email,failed_ns) VALUES(?,?)", email, cutoffs.Now.UnixNano())
		return err
	})
}

func (s Store) Save(ctx context.Context, session accounts.Session, cutoffs accounts.Cutoffs) error {
	return s.Pools.Write(ctx, func(tx *sql.Tx) error {
		if err := prune(ctx, tx, cutoffs); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO sessions(digest,account_id,expires_ns) VALUES(?,?,?)", session.Digest[:], session.AccountID, session.Expires.UnixNano())
		return err
	})
}

func (s Store) Lookup(ctx context.Context, digest accounts.Digest, now time.Time) (accounts.Principal, error) {
	var user accounts.Principal
	err := s.Pools.Reader.QueryRowContext(ctx, `SELECT a.id,a.email,a.role FROM sessions s JOIN accounts a ON s.account_id=a.id WHERE s.digest=? AND s.expires_ns>?`, digest[:], now.UnixNano()).Scan(&user.ID, &user.Email, &user.Role)
	if errors.Is(err, sql.ErrNoRows) {
		return accounts.Principal{}, accounts.ErrSession
	}
	return user, err
}

func (s Store) Revoke(ctx context.Context, digest accounts.Digest) error {
	return s.Pools.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE digest=?", digest[:])
		return err
	})
}
