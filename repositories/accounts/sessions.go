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
	insertSessionQuery         = `INSERT INTO sessions (user_id, token_hash, created_at, expires_at) VALUES (?, ?, ?, ?)`
	deleteExpiredSessionsQuery = `DELETE FROM sessions WHERE user_id = ? AND expires_at <= ?`
	findSessionQuery           = `SELECT users.id, users.email, users.role, sessions.expires_at FROM sessions JOIN users ON users.id = sessions.user_id WHERE sessions.token_hash = ?`
	deleteSessionQuery         = `DELETE FROM sessions WHERE token_hash = ?`
)

func (s *Store) CreateSession(ctx context.Context, session accounts.NewSession) error {
	_, err := s.db.ExecContext(ctx, insertSessionQuery,
		int64(session.UserID), session.TokenHash[:], session.CreatedAt.Unix(), session.ExpiresAt.Unix())
	if err != nil {
		return fmt.Errorf("insert session: %w", err)
	}
	return nil
}

func (s *Store) DeleteExpiredSessions(ctx context.Context, userID accounts.UserID, now time.Time) error {
	_, err := s.db.ExecContext(ctx, deleteExpiredSessionsQuery, int64(userID), now.Unix())
	if err != nil {
		return fmt.Errorf("delete expired sessions: %w", err)
	}
	return nil
}

func (s *Store) FindSession(ctx context.Context, tokenHash [32]byte) (accounts.SessionOwner, error) {
	var (
		id        int64
		email     string
		role      string
		expiresAt int64
	)
	err := s.db.QueryRowContext(ctx, findSessionQuery, tokenHash[:]).Scan(&id, &email, &role, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return accounts.SessionOwner{}, accounts.ErrSessionNotFound
	}
	if err != nil {
		return accounts.SessionOwner{}, fmt.Errorf("find session: %w", err)
	}
	return accounts.SessionOwner{
		Caller: accounts.Caller{
			ID:    accounts.UserID(id),
			Email: accounts.Email(email),
			Role:  accounts.Role(role),
		},
		ExpiresAt: time.Unix(expiresAt, 0),
	}, nil
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash [32]byte) error {
	_, err := s.db.ExecContext(ctx, deleteSessionQuery, tokenHash[:])
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}
