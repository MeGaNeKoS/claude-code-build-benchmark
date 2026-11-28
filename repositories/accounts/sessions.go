package accounts

import (
	"context"
	"database/sql"
	"errors"

	"roombooking/services/accounts"
)

func (s *Store) CreateSession(ctx context.Context, session accounts.Session) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO sessions (token_hash, account_id, expires_at) VALUES (?, ?, ?)`,
		session.TokenHash[:], string(session.AccountID), session.ExpiresAt.Unix())
	return storeError(err)
}

func (s *Store) SessionByTokenHash(ctx context.Context, hash accounts.TokenHash) (accounts.Session, error) {
	var accountID string
	var expiresAt int64
	err := s.db.QueryRowContext(ctx,
		`SELECT account_id, expires_at FROM sessions WHERE token_hash = ?`, hash[:]).Scan(&accountID, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return accounts.Session{}, accounts.ErrSessionNotFound
	}
	if err != nil {
		return accounts.Session{}, storeError(err)
	}
	return accounts.Session{
		TokenHash: hash,
		AccountID: accounts.AccountID(accountID),
		ExpiresAt: unixSecondsToTime(expiresAt),
	}, nil
}

func (s *Store) DeleteSession(ctx context.Context, hash accounts.TokenHash) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = ?`, hash[:])
	return storeError(err)
}
