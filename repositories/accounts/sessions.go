package accounts

import (
	"context"
	"database/sql"
	"errors"
	"time"

	accountsservice "room-booking/services/accounts"
)

func (s *Store) FindActor(ctx context.Context, digest accountsservice.TokenDigest, now time.Time) (accountsservice.Actor, bool, error) {
	const active = `
		SELECT a.id, a.email, a.role FROM sessions s JOIN accounts a ON s.account_id = a.id
		WHERE s.token_digest = ? AND s.expires_at > ? AND s.revoked_at IS NULL`
	var account accountsservice.Account
	var email string
	err := s.db.QueryRowContext(ctx, active, digest[:], now.Unix()).Scan(&account.ID, &email, &account.Role)
	if errors.Is(err, sql.ErrNoRows) {
		return accountsservice.Actor{}, false, nil
	}
	if err != nil {
		return accountsservice.Actor{}, false, storageError("look up bearer session", err)
	}
	if err := setStoredEmail(&account, email); err != nil {
		return accountsservice.Actor{}, false, err
	}
	return accountsservice.Actor(account), true, nil
}

func (w writer) CreateSession(session accountsservice.SessionRecord) error {
	const insert = "INSERT INTO sessions (token_digest, account_id, expires_at) VALUES (?, ?, ?)"
	if _, err := w.tx.ExecContext(w.ctx, insert, session.Digest[:], session.AccountID, session.ExpiresAt.Unix()); err != nil {
		return storageError("create bearer session", err)
	}
	return nil
}

func (w writer) RevokeSession(digest accountsservice.TokenDigest, now time.Time) error {
	const revoke = "UPDATE sessions SET revoked_at = ? WHERE token_digest = ? AND revoked_at IS NULL"
	if _, err := w.tx.ExecContext(w.ctx, revoke, now.Unix(), digest[:]); err != nil {
		return storageError("revoke bearer session", err)
	}
	return nil
}
