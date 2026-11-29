package accounts

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"roombooking/services/accounts"
)

const insertAccountSQL = `INSERT INTO accounts (email, password_hash, created_at)
VALUES (?, ?, ?)
ON CONFLICT (email) DO NOTHING
RETURNING id, created_at`

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) CreateAccount(ctx context.Context, account accounts.NewAccount) (accounts.Account, error) {
	var id int64
	var createdAtUnix int64
	err := s.db.QueryRowContext(ctx, insertAccountSQL,
		string(account.Email), string(account.PasswordHash), account.CreatedAt.UTC().Unix(),
	).Scan(&id, &createdAtUnix)
	if errors.Is(err, sql.ErrNoRows) {
		return accounts.Account{}, accounts.ErrEmailTaken
	}
	if err != nil {
		return accounts.Account{}, err
	}
	return accounts.Account{
		ID:        accounts.AccountID(id),
		Email:     account.Email,
		CreatedAt: time.Unix(createdAtUnix, 0).UTC(),
	}, nil
}
