package accounts

import (
	"context"
	"database/sql"
	"errors"
	"time"

	accountsservice "room-booking/services/accounts"
)

const identityColumns = "SELECT id, email, role, password_algorithm, password_rounds, password_salt, password_digest FROM accounts"

func (s *Store) FindIdentity(ctx context.Context, email accountsservice.Email) (accountsservice.Identity, bool, error) {
	return scanIdentity(s.db.QueryRowContext(ctx, identityColumns+" WHERE email = ?", email))
}

func (s *Store) FindAdmin(ctx context.Context) (accountsservice.Identity, bool, error) {
	return scanIdentity(s.db.QueryRowContext(ctx, identityColumns+" WHERE role = 'admin'"))
}

func (w writer) FindIdentity(email accountsservice.Email) (accountsservice.Identity, bool, error) {
	return scanIdentity(w.tx.QueryRowContext(w.ctx, identityColumns+" WHERE email = ?", email))
}

func (w writer) FindAdmin() (accountsservice.Identity, bool, error) {
	return scanIdentity(w.tx.QueryRowContext(w.ctx, identityColumns+" WHERE role = 'admin'"))
}

func scanIdentity(row *sql.Row) (accountsservice.Identity, bool, error) {
	var identity accountsservice.Identity
	var email string
	account := &identity.Account
	hash := &identity.Hash
	err := row.Scan(&account.ID, &email, &account.Role, &hash.Algorithm, &hash.Rounds, &hash.Salt, &hash.Digest)
	if errors.Is(err, sql.ErrNoRows) {
		return accountsservice.Identity{}, false, nil
	}
	if err != nil {
		return accountsservice.Identity{}, false, storageError("read account identity", err)
	}
	if err := setStoredEmail(account, email); err != nil {
		return accountsservice.Identity{}, false, err
	}
	return identity, true, nil
}

func setStoredEmail(account *accountsservice.Account, stored string) error {
	email, invalid := accountsservice.ParseEmail(stored)
	if invalid != nil || string(email) != stored {
		return errors.New("stored account email is invalid")
	}
	account.Email = email
	return nil
}

func (w writer) CreateAdmin(email accountsservice.Email, hash accountsservice.PasswordHash) error {
	_, err := insertAccount(w.ctx, w.tx, accountsservice.Identity{Account: accountsservice.Account{Email: email, Role: accountsservice.RoleAdmin}, Hash: hash})
	return err
}

func (w writer) RotateAdmin(id accountsservice.ID, hash accountsservice.PasswordHash, now time.Time) error {
	const update = "UPDATE accounts SET password_algorithm = ?, password_rounds = ?, password_salt = ?, password_digest = ? WHERE id = ?"
	if _, err := w.tx.ExecContext(w.ctx, update, hash.Algorithm, hash.Rounds, hash.Salt, hash.Digest, id); err != nil {
		return storageError("update admin password", err)
	}
	const revoke = "UPDATE sessions SET revoked_at = ? WHERE account_id = ? AND revoked_at IS NULL"
	if _, err := w.tx.ExecContext(w.ctx, revoke, now.Unix(), id); err != nil {
		return storageError("revoke admin sessions", err)
	}
	return nil
}
