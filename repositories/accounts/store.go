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
	return insertAccount(ctx, s.db, accountsservice.Identity{Account: accountsservice.Account{Email: email, Role: accountsservice.RoleMember}, Hash: hash})
}

type rowQuery interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func insertAccount(ctx context.Context, db rowQuery, identity accountsservice.Identity) (accountsservice.ID, error) {
	const insert = `
		INSERT INTO accounts (email, role, password_algorithm, password_rounds, password_salt, password_digest)
		VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT(email) DO NOTHING RETURNING id`
	hash := identity.Hash
	var id accountsservice.ID
	err := db.QueryRowContext(ctx, insert, identity.Account.Email, identity.Account.Role, hash.Algorithm, hash.Rounds, hash.Salt, hash.Digest).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, accountsservice.ErrEmailInUse
	}
	if err != nil {
		return 0, storageError("create account", err)
	}
	return id, nil
}

type writer struct {
	ctx context.Context
	tx  *sql.Tx
}

func (s *Store) Write(ctx context.Context, operation func(accountsservice.Writer) error) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return storageError("begin account write", err)
	}
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			err = errors.Join(err, storageError("roll back account write", rollbackErr))
		}
	}()
	if err := operation(writer{ctx: ctx, tx: tx}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return storageError("commit account write", err)
	}
	return nil
}

func storageError(operation string, err error) error {
	if sqlite.IsBusy(err) {
		return accountsservice.ErrStorageUnavailable
	}
	return fmt.Errorf("%s: %w", operation, err)
}
