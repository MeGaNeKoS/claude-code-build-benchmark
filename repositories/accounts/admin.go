package accounts

import (
	"context"
	"database/sql"
	"errors"

	"roombooking/services/accounts"
)

func (s *Store) EnsureAdmin(ctx context.Context, admin accounts.Account) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return storeError(err)
	}
	defer rollbackUnlessCommitted(tx, &err)
	adminID, err := upsertAdmin(ctx, tx, admin)
	if err != nil {
		return err
	}
	if err := demoteAdminsExcept(ctx, tx, adminID); err != nil {
		return err
	}
	return storeError(tx.Commit())
}

func upsertAdmin(ctx context.Context, tx *sql.Tx, admin accounts.Account) (accounts.AccountID, error) {
	var existingID string
	err := tx.QueryRowContext(ctx, `SELECT id FROM accounts WHERE email = ?`, string(admin.Email)).Scan(&existingID)
	if errors.Is(err, sql.ErrNoRows) {
		return admin.ID, insertAccount(ctx, tx, admin)
	}
	if err != nil {
		return "", storeError(err)
	}
	return promoteAccount(ctx, tx, accounts.AccountID(existingID), admin.PasswordHash)
}

func promoteAccount(ctx context.Context, tx *sql.Tx, id accounts.AccountID, hash accounts.PasswordHash) (accounts.AccountID, error) {
	_, err := tx.ExecContext(ctx,
		`UPDATE accounts SET role = ?, password_hash = ? WHERE id = ?`,
		string(accounts.RoleAdmin), string(hash), string(id))
	if err != nil {
		return "", storeError(err)
	}
	return id, nil
}

func demoteAdminsExcept(ctx context.Context, tx *sql.Tx, keep accounts.AccountID) error {
	_, err := tx.ExecContext(ctx,
		`UPDATE accounts SET role = ? WHERE role = ? AND id <> ?`,
		string(accounts.RoleMember), string(accounts.RoleAdmin), string(keep))
	return storeError(err)
}
