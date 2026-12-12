package accounts

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"room-booking/infrastructure/sqlite"
	accountsservice "room-booking/services/accounts"
)

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) CreateMember(ctx context.Context, email accountsservice.Email, hash accountsservice.PasswordHash) (accountsservice.ID, error) {
	const insert = `
		INSERT INTO accounts (email, role, password_algorithm, password_rounds, password_salt, password_digest)
		VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT(email) DO NOTHING RETURNING id`
	var id accountsservice.ID
	err := s.db.QueryRowContext(ctx, insert, email, accountsservice.RoleMember, hash.Algorithm, hash.Rounds, hash.Salt, hash.Digest).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, accountsservice.ErrEmailInUse
	}
	if err != nil {
		return 0, storageError("create member", err)
	}
	return id, nil
}

func storageError(operation string, err error) error {
	if sqlite.IsBusy(err) {
		return accountsservice.ErrStorageUnavailable
	}
	return fmt.Errorf("%s: %w", operation, err)
}
