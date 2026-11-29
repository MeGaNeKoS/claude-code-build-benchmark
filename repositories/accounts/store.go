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

func isUniqueViolation(err error) bool {
	var sqliteErr *sqlite.Error
	return errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE
}
