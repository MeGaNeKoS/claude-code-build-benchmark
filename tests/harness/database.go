package harness

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"testing"
)

const (
	driverName                = "sqlite"
	passwordHashOfEmailSQL    = `SELECT password_hash FROM accounts WHERE email = ?`
	countAccountsWithEmailSQL = `SELECT COUNT(*) FROM accounts WHERE email = ?`
	sessionCountByHashSQL     = `SELECT COUNT(*) FROM sessions WHERE token_hash = ?`
	signInFailureCountSQL     = `SELECT COUNT(*) FROM sign_in_failures WHERE email = ?`
	signInFailureRowsSQL      = `SELECT * FROM sign_in_failures ORDER BY id`
	waitlistEntryRowsSQL      = `SELECT * FROM waitlist_entries ORDER BY id`
	nullColumnText            = "NULL"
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

const sessionRowsSQL = `SELECT CAST(token_hash AS TEXT), CAST(account_id AS TEXT), CAST(created_at AS TEXT), CAST(expires_at AS TEXT) FROM sessions ORDER BY token_hash`

func (i *Instance) SessionRows(t *testing.T) [][]string {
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
	rows, err := database.Query(sessionRowsSQL)
	if err != nil {
		t.Fatalf("read sessions: %v", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			t.Errorf("close session rows: %v", err)
		}
	}()
	var sessions [][]string
	for rows.Next() {
		var tokenHash, accountID, createdAt, expiresAt string
		if err := rows.Scan(&tokenHash, &accountID, &createdAt, &expiresAt); err != nil {
			t.Fatalf("scan session row: %v", err)
		}
		sessions = append(sessions, []string{tokenHash, accountID, createdAt, expiresAt})
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate sessions: %v", err)
	}
	return sessions
}

func (i *Instance) SessionExists(t *testing.T, token string) bool {
	t.Helper()
	sum := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(sum[:])
	database := openDatabase(t, i.DBPath)
	var count int
	if err := database.QueryRow(sessionCountByHashSQL, tokenHash).Scan(&count); err != nil {
		t.Fatalf("count session by hash: %v", err)
	}
	return count > 0
}

func (i *Instance) SignInFailureCount(t *testing.T, email string) int {
	t.Helper()
	database := openDatabase(t, i.DBPath)
	var count int
	if err := database.QueryRow(signInFailureCountSQL, email).Scan(&count); err != nil {
		t.Fatalf("count sign in failures of %s: %v", email, err)
	}
	return count
}

func (i *Instance) SignInFailureRows(t *testing.T) [][]string {
	t.Helper()
	return i.queryRows(t, signInFailureRowsSQL)
}

func (i *Instance) WaitlistEntryRows(t *testing.T) [][]string {
	t.Helper()
	return i.queryRows(t, waitlistEntryRowsSQL)
}

func (i *Instance) queryRows(t *testing.T, query string) [][]string {
	t.Helper()
	database := openDatabase(t, i.DBPath)
	rows, err := database.Query(query)
	if err != nil {
		t.Fatalf("read rows: %v", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			t.Errorf("close rows: %v", err)
		}
	}()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatalf("read columns: %v", err)
	}
	var found [][]string
	for rows.Next() {
		values := make([]sql.NullString, len(columns))
		destinations := make([]any, len(columns))
		for index := range values {
			destinations[index] = &values[index]
		}
		if err := rows.Scan(destinations...); err != nil {
			t.Fatalf("scan row: %v", err)
		}
		found = append(found, textOfColumns(values))
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate rows: %v", err)
	}
	return found
}

func textOfColumns(values []sql.NullString) []string {
	texts := make([]string, len(values))
	for index, value := range values {
		texts[index] = nullColumnText
		if value.Valid {
			texts[index] = value.String
		}
	}
	return texts
}
