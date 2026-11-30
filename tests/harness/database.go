package harness

import (
	"database/sql"
	"testing"
)

const (
	driverName                = "sqlite"
	passwordHashOfEmailSQL    = `SELECT password_hash FROM accounts WHERE email = ?`
	countAccountsWithEmailSQL = `SELECT COUNT(*) FROM accounts WHERE email = ?`
)

func (i *Instance) PasswordHashOf(t *testing.T, email string) string {
	t.Helper()
	database, err := sql.Open(driverName, i.DBPath)
	if err != nil {
		t.Fatalf("open database file: %v", err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			t.Errorf("close database file: %v", err)
		}
	}()
	var hash string
	if err := database.QueryRow(passwordHashOfEmailSQL, email).Scan(&hash); err != nil {
		t.Fatalf("read password_hash of %s: %v", email, err)
	}
	return hash
}

func (i *Instance) CountAccountsWithEmail(t *testing.T, email string) int {
	t.Helper()
	database, err := sql.Open(driverName, i.DBPath)
	if err != nil {
		t.Fatalf("open database file: %v", err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			t.Errorf("close database file: %v", err)
		}
	}()
	var count int
	if err := database.QueryRow(countAccountsWithEmailSQL, email).Scan(&count); err != nil {
		t.Fatalf("count accounts with %s: %v", email, err)
	}
	return count
}
