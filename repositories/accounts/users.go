package accountsrepo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"

	"roombooking/services/accounts"
)

const (
	sqliteConstraintUnique = 2067
	insertUserQuery        = `INSERT INTO users (email, password_hash, role, created_at) VALUES (?, ?, ?, ?) RETURNING id`
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) CreateUser(ctx context.Context, user accounts.NewUser) (accounts.Account, error) {
	var id int64
	createdAt := user.CreatedAt.Unix()
	err := s.db.QueryRowContext(ctx, insertUserQuery, string(user.Email), user.PasswordHash, string(user.Role), createdAt).Scan(&id)
	if err != nil {
		return accounts.Account{}, userWriteError(err)
	}
	return accounts.Account{
		ID:        accounts.UserID(id),
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: time.Unix(createdAt, 0).UTC(),
	}, nil
}

func userWriteError(err error) error {
	var sqliteErr *sqlite.Error
	if errors.As(err, &sqliteErr) && sqliteErr.Code() == sqliteConstraintUnique {
		return accounts.ErrEmailTaken
	}
	return fmt.Errorf("insert user: %w", err)
}
