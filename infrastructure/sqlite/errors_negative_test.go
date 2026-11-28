package sqlite

import (
	"context"
	"database/sql"
	"testing"
)

func TestDriverChecksRefuseOtherConstraintsAndNoError(t *testing.T) {
	db := openTestDatabase(t)
	if err := insertAccount(t, db, "first", "ann@example.com"); err != nil {
		t.Fatalf("seed account: %v", err)
	}
	missingAccount := func() error {
		_, err := db.ExecContext(context.Background(),
			`INSERT INTO sessions (token_hash, account_id, expires_at) VALUES (x'00', 'missing', 0)`)
		return err
	}
	rows := []struct {
		name string
		err  func() error
	}{
		{name: "foreign key violation", err: missingAccount},
		{name: "check violation", err: func() error {
			_, err := db.ExecContext(context.Background(),
				`INSERT INTO accounts (id, email, role, password_hash, created_at) VALUES ('c', 'c@example.com', 'owner', 'hash', 0)`)
			return err
		}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			err := row.err()
			if err == nil {
				t.Fatal("insert succeeded, want a constraint violation")
			}
			if IsUniqueViolation(err) {
				t.Errorf("IsUniqueViolation(%v) = true, want false", err)
			}
			if IsBusy(err) {
				t.Errorf("IsBusy(%v) = true, want false", err)
			}
		})
	}
}

func TestDriverChecksRefuseNilAndNoRows(t *testing.T) {
	rows := []struct {
		name string
		err  error
	}{
		{name: "nil", err: nil},
		{name: "sql.ErrNoRows", err: sql.ErrNoRows},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			if IsUniqueViolation(row.err) {
				t.Errorf("IsUniqueViolation = true, want false")
			}
			if IsBusy(row.err) {
				t.Errorf("IsBusy = true, want false")
			}
		})
	}
}
