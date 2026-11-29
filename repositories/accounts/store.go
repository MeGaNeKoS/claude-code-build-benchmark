package accounts

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	accountsservice "roombooking/services/accounts"
)

const insertAccountSQL = `INSERT INTO accounts (email, password_hash, role, created_at)
VALUES (?, ?, ?, ?)
RETURNING id`

const findCredentialsSQL = `SELECT id, password_hash FROM accounts WHERE email = ?`

const insertSessionSQL = `INSERT INTO sessions (token_hash, account_id, created_at, expires_at)
VALUES (?, ?, ?, ?)`

const findSessionSQL = `SELECT a.id, a.email, a.role, a.created_at, s.expires_at
FROM sessions s
JOIN accounts a ON a.id = s.account_id
WHERE s.token_hash = ?`

const deleteSessionSQL = `DELETE FROM sessions WHERE token_hash = ?`

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) CreateAccount(ctx context.Context, account accountsservice.NewAccount) (accountsservice.Account, error) {
	createdAt := account.CreatedAt.UTC()
	var id int64
	err := s.db.QueryRowContext(ctx, insertAccountSQL,
		string(account.Email),
		string(account.PasswordHash),
		string(account.Role),
		createdAt.Unix(),
	).Scan(&id)
	if isUniqueViolation(err) {
		return accountsservice.Account{}, accountsservice.ErrEmailTaken
	}
	if err != nil {
		return accountsservice.Account{}, fmt.Errorf("insert account: %w", err)
	}
	return accountsservice.Account{
		ID:        accountsservice.AccountID(id),
		Email:     account.Email,
		Role:      account.Role,
		CreatedAt: time.Unix(createdAt.Unix(), 0).UTC(),
	}, nil
}

func (s *Store) FindCredentials(ctx context.Context, email accountsservice.Email) (accountsservice.Credentials, error) {
	var id int64
	var passwordHash string
	err := s.db.QueryRowContext(ctx, findCredentialsSQL, string(email)).Scan(&id, &passwordHash)
	if errors.Is(err, sql.ErrNoRows) {
		return accountsservice.Credentials{}, accountsservice.ErrAccountNotFound
	}
	if err != nil {
		return accountsservice.Credentials{}, fmt.Errorf("find credentials: %w", err)
	}
	return accountsservice.Credentials{
		AccountID:    accountsservice.AccountID(id),
		PasswordHash: accountsservice.PasswordHash(passwordHash),
	}, nil
}

func (s *Store) CreateSession(ctx context.Context, session accountsservice.NewSession) error {
	_, err := s.db.ExecContext(ctx, insertSessionSQL,
		string(session.TokenHash),
		int64(session.AccountID),
		session.CreatedAt.UTC().Unix(),
		session.ExpiresAt.UTC().Unix(),
	)
	if err != nil {
		return fmt.Errorf("insert session: %w", err)
	}
	return nil
}

func (s *Store) FindSession(ctx context.Context, tokenHash accountsservice.TokenHash) (accountsservice.Session, error) {
	var id, createdAt, expiresAt int64
	var email, role string
	err := s.db.QueryRowContext(ctx, findSessionSQL, string(tokenHash)).Scan(&id, &email, &role, &createdAt, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return accountsservice.Session{}, accountsservice.ErrSessionNotFound
	}
	if err != nil {
		return accountsservice.Session{}, fmt.Errorf("find session: %w", err)
	}
	return accountsservice.Session{
		Account: accountsservice.Account{
			ID:        accountsservice.AccountID(id),
			Email:     accountsservice.Email(email),
			Role:      accountsservice.Role(role),
			CreatedAt: time.Unix(createdAt, 0).UTC(),
		},
		ExpiresAt: time.Unix(expiresAt, 0).UTC(),
	}, nil
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash accountsservice.TokenHash) error {
	_, err := s.db.ExecContext(ctx, deleteSessionSQL, string(tokenHash))
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var sqliteErr *sqlite.Error
	return errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE
}
