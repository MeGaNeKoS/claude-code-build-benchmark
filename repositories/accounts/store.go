package accounts

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	accountsservice "roombooking/services/accounts"
)

const insertAccountSQL = `INSERT INTO accounts (email, password_hash, role, created_at)
VALUES (?, ?, ?, ?)
RETURNING id`

const findCredentialsSQL = `SELECT id, password_hash FROM accounts WHERE email = ?`

const emailsByIDSQLFormat = `SELECT id, email FROM accounts WHERE id IN (%s)`

const insertSessionSQL = `INSERT INTO sessions (token_hash, account_id, created_at, expires_at)
VALUES (?, ?, ?, ?)`

const findSessionSQL = `SELECT a.id, a.email, a.role, a.created_at, s.expires_at
FROM sessions s
JOIN accounts a ON a.id = s.account_id
WHERE s.token_hash = ?`

const deleteSessionSQL = `DELETE FROM sessions WHERE token_hash = ?`

const deleteStaleSignInFailuresSQL = `DELETE FROM sign_in_failures WHERE email = ? AND failed_at <= ?`

const recentSignInFailuresSQL = `SELECT failed_at FROM sign_in_failures WHERE email = ? ORDER BY failed_at`

const insertSignInFailureSQL = `INSERT INTO sign_in_failures (email, failed_at) VALUES (?, ?)`

const deleteSignInFailuresSQL = `DELETE FROM sign_in_failures WHERE email = ?`

const ensureAdminSQL = `INSERT INTO accounts (email, password_hash, role, created_at)
VALUES (?, ?, ?, ?)
ON CONFLICT (email) DO UPDATE SET role = excluded.role`

const demoteOtherAdminsSQL = `UPDATE accounts SET role = ? WHERE role = ? AND email <> ?`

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

func (s *Store) EmailsByID(ctx context.Context, ids []accountsservice.AccountID) (emails map[accountsservice.AccountID]accountsservice.Email, err error) {
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = int64(id)
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?, ", len(ids)), ", ")
	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(emailsByIDSQLFormat, placeholders), args...)
	if err != nil {
		return nil, fmt.Errorf("query emails by id: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()

	emails = make(map[accountsservice.AccountID]accountsservice.Email, len(ids))
	for rows.Next() {
		var id int64
		var email string
		if err := rows.Scan(&id, &email); err != nil {
			return nil, fmt.Errorf("scan email: %w", err)
		}
		emails[accountsservice.AccountID(id)] = accountsservice.Email(email)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read emails: %w", err)
	}
	return emails, nil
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

func (s *Store) RecordSignInAttempt(ctx context.Context, attempt accountsservice.SignInAttempt, admit func([]time.Time) error) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin sign in attempt: %w", err)
	}
	defer func() { err = settleTransaction(tx, err) }()

	email := string(attempt.Email)
	if _, err := tx.ExecContext(ctx, deleteStaleSignInFailuresSQL, email, attempt.Since.UTC().Unix()); err != nil {
		return fmt.Errorf("delete stale sign in failures: %w", err)
	}
	recentFailures, err := loadRecentSignInFailures(ctx, tx, email)
	if err != nil {
		return err
	}
	if err := admit(recentFailures); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, insertSignInFailureSQL, email, attempt.AttemptAt.UTC().Unix()); err != nil {
		return fmt.Errorf("insert sign in failure: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit sign in attempt: %w", err)
	}
	return nil
}

func settleTransaction(tx *sql.Tx, err error) error {
	rollbackErr := tx.Rollback()
	if rollbackErr == nil || errors.Is(rollbackErr, sql.ErrTxDone) {
		return err
	}
	return errors.Join(err, fmt.Errorf("roll back transaction: %w", rollbackErr))
}

func loadRecentSignInFailures(ctx context.Context, tx *sql.Tx, email string) (failures []time.Time, err error) {
	rows, err := tx.QueryContext(ctx, recentSignInFailuresSQL, email)
	if err != nil {
		return nil, fmt.Errorf("load sign in failures: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()

	for rows.Next() {
		var failedAt int64
		if err := rows.Scan(&failedAt); err != nil {
			return nil, fmt.Errorf("scan sign in failure: %w", err)
		}
		failures = append(failures, time.Unix(failedAt, 0).UTC())
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read sign in failures: %w", err)
	}
	return failures, nil
}

func (s *Store) ClearSignInFailures(ctx context.Context, email accountsservice.Email) error {
	if _, err := s.db.ExecContext(ctx, deleteSignInFailuresSQL, string(email)); err != nil {
		return fmt.Errorf("clear sign in failures: %w", err)
	}
	return nil
}

func (s *Store) EnsureAdmin(ctx context.Context, admin accountsservice.NewAdmin) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin admin account: %w", err)
	}
	defer func() { err = settleTransaction(tx, err) }()

	email := string(admin.Email)
	if _, err := tx.ExecContext(ctx, ensureAdminSQL,
		email,
		string(admin.PasswordHash),
		string(accountsservice.RoleAdmin),
		admin.CreatedAt.UTC().Unix(),
	); err != nil {
		return fmt.Errorf("ensure admin account: %w", err)
	}
	if _, err := tx.ExecContext(ctx, demoteOtherAdminsSQL,
		string(accountsservice.RolePerson),
		string(accountsservice.RoleAdmin),
		email,
	); err != nil {
		return fmt.Errorf("demote other admins: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit admin account: %w", err)
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var sqliteErr *sqlite.Error
	return errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE
}
