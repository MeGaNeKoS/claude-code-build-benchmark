package accounts

import (
	"context"
	"database/sql"
	"encoding/base64"
	"net/http"
	"strings"
	"testing"

	_ "modernc.org/sqlite"

	"roombooking/tests/testapp"
)

const (
	pbkdf2SchemeName       = "pbkdf2-sha256"
	passwordHashIterations = "600000"
	passwordSaltBytes      = 16
	passwordKeyBytes       = 32
	passwordHashFieldCount = 4
)

func TestSignUpAnswersCreatedMemberAccount(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})

	got := postSignUp(t, program.Server.URL, signUpBody(t, "ann@example.com", "correct horse battery"))

	if got.status != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}
	account := decodeAccount(t, got)
	if account.ID <= 0 || account.Email != "ann@example.com" || account.Role != "member" {
		t.Errorf("account = %+v, want a positive id, ann@example.com, member", account)
	}
}

func TestSignUpAnswersNormalizedEmail(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})

	got := postSignUp(t, program.Server.URL, signUpBody(t, " Ann@Example.COM ", "correct horse battery"))

	if got.status != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}
	if email := decodeAccount(t, got).Email; email != "ann@example.com" {
		t.Errorf("email = %q, want ann@example.com", email)
	}
}

func TestSignUpAcceptsPasswordsAtAndInsideTheLimits(t *testing.T) {
	t.Parallel()
	rows := []struct {
		name     string
		password string
	}{
		{name: "twelve characters", password: "abcdefghijkl"},
		{name: "one hundred twenty eight characters", password: strings.Repeat("a", 128)},
		{name: "twelve characters of multi byte runes", password: strings.Repeat("é", 11) + " "},
		{name: "thirteen characters padded with spaces", password: " abcdefghijk "},
	}

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			program := testapp.New(t, testapp.Options{})

			got := postSignUp(t, program.Server.URL, signUpBody(t, "ann@example.com", row.password))

			if got.status != http.StatusCreated {
				t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
			}
		})
	}
}

func TestSignUpStoresPBKDF2HashNeverThePassword(t *testing.T) {
	t.Parallel()
	const password = "correct horse battery"
	program := testapp.New(t, testapp.Options{})
	got := postSignUp(t, program.Server.URL, signUpBody(t, "ann@example.com", password))
	if got.status != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}
	account := decodeAccount(t, got)

	stored := storedPasswordHash(t, program.DatabasePath, account.ID)

	fields := strings.Split(stored, "$")
	if len(fields) != passwordHashFieldCount {
		t.Fatalf("stored hash %q has %d fields, want %d", stored, len(fields), passwordHashFieldCount)
	}
	if fields[0] != pbkdf2SchemeName || fields[1] != passwordHashIterations {
		t.Errorf("stored hash scheme and iterations = %s$%s, want %s$%s", fields[0], fields[1], pbkdf2SchemeName, passwordHashIterations)
	}
	assertDecodedLength(t, "salt", fields[2], passwordSaltBytes)
	assertDecodedLength(t, "key", fields[3], passwordKeyBytes)
	if strings.Contains(stored, password) {
		t.Errorf("stored hash %q contains the password text", stored)
	}
}

func storedPasswordHash(t *testing.T, databasePath string, userID int64) string {
	t.Helper()
	database, err := sql.Open("sqlite", databasePath)
	if err != nil {
		t.Fatalf("open database %s: %v", databasePath, err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	}()
	var stored string
	if err := database.QueryRowContext(context.Background(), "SELECT password_hash FROM users WHERE id = ?", userID).Scan(&stored); err != nil {
		t.Fatalf("read password hash of user %d: %v", userID, err)
	}
	return stored
}

func assertDecodedLength(t *testing.T, name, encoded string, wantBytes int) {
	t.Helper()
	decoded, err := base64.RawStdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatalf("decode %s %q: %v", name, encoded, err)
	}
	if len(decoded) != wantBytes {
		t.Errorf("%s has %d bytes, want %d", name, len(decoded), wantBytes)
	}
}
