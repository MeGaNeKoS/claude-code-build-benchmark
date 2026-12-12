package accounts

import (
	"context"
	"database/sql"
	"errors"
	"room-booking/infrastructure/database"
	"room-booking/services/accounts"
)

type Store struct{ Pools *database.Pools }

func (s Store) Administrator(ctx context.Context) (*accounts.Record, error) {
	return record(s.Pools.Reader.QueryRowContext(ctx, "SELECT id,email,role,salt,digest,iterations FROM accounts WHERE role='admin'"))
}

func record(row *sql.Row) (*accounts.Record, error) {
	var user accounts.Record
	err := row.Scan(&user.ID, &user.Email, &user.Role, &user.Password.Salt, &user.Password.Digest, &user.Password.Iterations)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s Store) Create(ctx context.Context, user accounts.Record) (accounts.Principal, error) {
	err := s.Pools.Write(ctx, func(tx *sql.Tx) error {
		row := tx.QueryRowContext(ctx, `INSERT INTO accounts(email,role,salt,digest,iterations) VALUES(?,?,?,?,?) ON CONFLICT(email) DO NOTHING RETURNING id`,
			user.Email, user.Role, user.Password.Salt, user.Password.Digest, user.Password.Iterations)
		if err := row.Scan(&user.ID); errors.Is(err, sql.ErrNoRows) {
			return accounts.ErrEmailTaken
		} else {
			return err
		}
	})
	return user.Principal, err
}

func (s Store) Rotate(ctx context.Context, id int64, hash accounts.Hash) error {
	return s.Pools.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "UPDATE accounts SET salt=?,digest=?,iterations=? WHERE id=?", hash.Salt, hash.Digest, hash.Iterations, id)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "DELETE FROM sessions WHERE account_id=?", id)
		return err
	})
}
