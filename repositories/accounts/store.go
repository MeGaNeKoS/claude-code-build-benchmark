package accounts

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"roombooking/services/accounts"
)

const findEmailsSQLPrefix = `SELECT id, email FROM accounts WHERE id IN (`

const insertAccountSQL = `INSERT INTO accounts (email, password_hash, created_at)
VALUES (?, ?, ?)
ON CONFLICT (email) DO NOTHING
RETURNING id, created_at`

const findCredentialsSQL = `SELECT id, password_hash FROM accounts WHERE email = ?`

const insertSessionSQL = `INSERT INTO sessions (token_hash, account_id, created_at, expires_at)
VALUES (?, ?, ?, ?)`

const findSessionSQL = `SELECT sessions.account_id, accounts.email, sessions.expires_at
FROM sessions
JOIN accounts ON accounts.id = sessions.account_id
WHERE sessions.token_hash = ?`

const deleteSessionSQL = `DELETE FROM sessions WHERE token_hash = ?`

const recordSignInAttemptSQL = `INSERT INTO sign_in_failures (email, failed_at)
SELECT ?, ?
WHERE (SELECT COUNT(*) FROM sign_in_failures WHERE email = ? AND failed_at > ?) < ?`

const deleteSignInFailuresSQL = `DELETE FROM sign_in_failures WHERE email = ?`

const deleteSessionsExpiredBySQL = `DELETE FROM sessions WHERE expires_at <= ?`

const deleteSignInFailuresBeforeSQL = `DELETE FROM sign_in_failures WHERE failed_at <= ?`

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

func (s *Store) FindCredentials(ctx context.Context, email accounts.Email) (accounts.Credentials, error) {
	var id int64
	var passwordHash string
	err := s.db.QueryRowContext(ctx, findCredentialsSQL, string(email)).Scan(&id, &passwordHash)
	if errors.Is(err, sql.ErrNoRows) {
		return accounts.Credentials{}, accounts.ErrAccountNotFound
	}
	if err != nil {
		return accounts.Credentials{}, err
	}
	return accounts.Credentials{
		AccountID:    accounts.AccountID(id),
		PasswordHash: accounts.PasswordHash(passwordHash),
	}, nil
}

func (s *Store) FindEmails(ctx context.Context, ids []accounts.AccountID) (emails map[accounts.AccountID]accounts.Email, err error) {
	emails = make(map[accounts.AccountID]accounts.Email, len(ids))
	if len(ids) == 0 {
		return emails, nil
	}
	rows, err := s.db.QueryContext(ctx, findEmailsSQL(len(ids)), accountIDArgs(ids)...)
	if err != nil {
		return nil, err
	}
	defer closeRows(rows, &err)
	for rows.Next() {
		var id int64
		var email string
		if err = rows.Scan(&id, &email); err != nil {
			return nil, err
		}
		emails[accounts.AccountID(id)] = accounts.Email(email)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return emails, nil
}

func findEmailsSQL(count int) string {
	placeholders := strings.TrimSuffix(strings.Repeat("?, ", count), ", ")
	return findEmailsSQLPrefix + placeholders + ")"
}

func accountIDArgs(ids []accounts.AccountID) []any {
	args := make([]any, 0, len(ids))
	for _, id := range ids {
		args = append(args, int64(id))
	}
	return args
}

func closeRows(rows *sql.Rows, err *error) {
	if closeErr := rows.Close(); closeErr != nil {
		*err = errors.Join(*err, closeErr)
	}
}

func (s *Store) CreateSession(ctx context.Context, session accounts.NewSession) error {
	_, err := s.db.ExecContext(ctx, insertSessionSQL,
		string(session.Key), int64(session.AccountID), session.CreatedAt.UTC().Unix(), session.ExpiresAt.UTC().Unix(),
	)
	return err
}

func (s *Store) FindSession(ctx context.Context, key accounts.SessionKey) (accounts.SessionRecord, error) {
	var accountID int64
	var email string
	var expiresAtUnix int64
	err := s.db.QueryRowContext(ctx, findSessionSQL, string(key)).Scan(&accountID, &email, &expiresAtUnix)
	if errors.Is(err, sql.ErrNoRows) {
		return accounts.SessionRecord{}, accounts.ErrSessionNotFound
	}
	if err != nil {
		return accounts.SessionRecord{}, err
	}
	return accounts.SessionRecord{
		AccountID: accounts.AccountID(accountID),
		Email:     accounts.Email(email),
		ExpiresAt: time.Unix(expiresAtUnix, 0).UTC(),
	}, nil
}

func (s *Store) DeleteSession(ctx context.Context, key accounts.SessionKey) error {
	_, err := s.db.ExecContext(ctx, deleteSessionSQL, string(key))
	return err
}

func (s *Store) RecordSignInAttempt(ctx context.Context, attempt accounts.SignInAttempt) (bool, error) {
	result, err := s.db.ExecContext(ctx, recordSignInAttemptSQL,
		string(attempt.Email), attempt.At.UTC().Unix(),
		string(attempt.Email), attempt.WindowStart.UTC().Unix(), attempt.Limit,
	)
	if err != nil {
		return false, err
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return inserted == 1, nil
}

func (s *Store) ClearSignInFailures(ctx context.Context, email accounts.Email) error {
	_, err := s.db.ExecContext(ctx, deleteSignInFailuresSQL, string(email))
	return err
}

func (s *Store) DeleteSessionsExpiredBy(ctx context.Context, at time.Time) (int64, error) {
	return s.execCount(ctx, deleteSessionsExpiredBySQL, at.UTC().Unix())
}

func (s *Store) DeleteSignInFailuresBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	return s.execCount(ctx, deleteSignInFailuresBeforeSQL, cutoff.UTC().Unix())
}

func (s *Store) execCount(ctx context.Context, query string, args ...any) (int64, error) {
	result, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
