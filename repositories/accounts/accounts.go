package accounts

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"roombooking/services/accounts"
)

func (s *Store) CreateAccount(ctx context.Context, account accounts.Account) error {
	return insertAccount(ctx, s.db, account)
}

type execContexter interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func insertAccount(ctx context.Context, executor execContexter, account accounts.Account) error {
	_, err := executor.ExecContext(ctx,
		`INSERT INTO accounts (id, email, role, password_hash, created_at) VALUES (?, ?, ?, ?, ?)`,
		string(account.ID), string(account.Email), string(account.Role), string(account.PasswordHash), account.CreatedAt.Unix())
	return storeError(err)
}

func (s *Store) AccountByEmail(ctx context.Context, email accounts.Email) (accounts.Account, error) {
	return s.queryAccount(ctx,
		`SELECT id, email, role, password_hash, created_at FROM accounts WHERE email = ?`, string(email))
}

func (s *Store) AccountByID(ctx context.Context, id accounts.AccountID) (accounts.Account, error) {
	return s.queryAccount(ctx,
		`SELECT id, email, role, password_hash, created_at FROM accounts WHERE id = ?`, string(id))
}

func (s *Store) queryAccount(ctx context.Context, query string, arg string) (accounts.Account, error) {
	var account accounts.Account
	var id, email, role, passwordHash string
	var createdAt int64
	err := s.db.QueryRowContext(ctx, query, arg).Scan(&id, &email, &role, &passwordHash, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return accounts.Account{}, accounts.ErrAccountNotFound
	}
	if err != nil {
		return accounts.Account{}, storeError(err)
	}
	account.ID = accounts.AccountID(id)
	account.Email = accounts.Email(email)
	account.Role = accounts.Role(role)
	account.PasswordHash = accounts.PasswordHash(passwordHash)
	account.CreatedAt = unixSecondsToTime(createdAt)
	return account, nil
}

func (s *Store) EmailsByID(ctx context.Context, ids []accounts.AccountID) (emails map[accounts.AccountID]accounts.Email, err error) {
	emails = make(map[accounts.AccountID]accounts.Email, len(ids))
	if len(ids) == 0 {
		return emails, nil
	}
	args := make([]any, len(ids))
	for index, id := range ids {
		args[index] = string(id)
	}
	query := `SELECT id, email FROM accounts WHERE id IN (` + placeholders(len(ids)) + `)`
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, storeError(err)
	}
	defer closeRowsInto(rows, &err)
	for rows.Next() {
		var id, email string
		if err := rows.Scan(&id, &email); err != nil {
			return nil, storeError(err)
		}
		emails[accounts.AccountID(id)] = accounts.Email(email)
	}
	if err := rows.Err(); err != nil {
		return nil, storeError(err)
	}
	return emails, nil
}

func placeholders(count int) string {
	marks := make([]string, count)
	for index := range marks {
		marks[index] = "?"
	}
	return strings.Join(marks, ", ")
}
