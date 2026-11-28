package accounts

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"roombooking/infrastructure/sqlite"
	"roombooking/services/accounts"
)

const testHeldWriteLimit = 15 * time.Second

var testInstant = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

type testStore struct {
	store *Store
	db    *sql.DB
	path  string
}

func openTestStore(t *testing.T) testStore {
	t.Helper()
	path := filepath.Join(t.TempDir(), "accounts.db")
	db, err := sqlite.Open(context.Background(), path)
	if err != nil {
		t.Fatalf("sqlite.Open: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})
	return testStore{store: New(db), db: db, path: path}
}

func testAccount(id accounts.AccountID, email accounts.Email) accounts.Account {
	return accounts.Account{
		ID:           id,
		Email:        email,
		Role:         accounts.RoleMember,
		PasswordHash: "pbkdf2-sha256$1000$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
		CreatedAt:    testInstant,
	}
}

func mustCreateAccount(t *testing.T, store *Store, account accounts.Account) {
	t.Helper()
	if err := store.CreateAccount(context.Background(), account); err != nil {
		t.Fatalf("CreateAccount(%s): %v", account.Email, err)
	}
}

func holdWriteLock(t *testing.T, path string) {
	t.Helper()
	holder, err := sqlite.Open(context.Background(), path)
	if err != nil {
		t.Fatalf("sqlite.Open holder: %v", err)
	}
	t.Cleanup(func() {
		if err := holder.Close(); err != nil {
			t.Errorf("close holder: %v", err)
		}
	})
	held, err := holder.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatalf("BeginTx holder: %v", err)
	}
	t.Cleanup(func() {
		if err := held.Rollback(); err != nil && err != sql.ErrTxDone {
			t.Errorf("rollback holder: %v", err)
		}
	})
}

func countFailures(t *testing.T, db *sql.DB, email accounts.Email) int {
	t.Helper()
	var count int
	if err := db.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM sign_in_failures WHERE email = ?`, string(email)).Scan(&count); err != nil {
		t.Fatalf("count failures: %v", err)
	}
	return count
}
