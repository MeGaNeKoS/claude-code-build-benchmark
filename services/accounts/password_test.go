package accounts

import (
	"bytes"
	"crypto/pbkdf2"
	"crypto/sha256"
	"testing"
)

const testPassword = "correct horse battery"

func hashForTest(t *testing.T, password string) string {
	t.Helper()
	salt := bytes.Repeat([]byte{0x2a}, saltBytes)
	key, err := pbkdf2.Key(sha256.New, password, salt, pbkdf2Iterations, keyBytes)
	if err != nil {
		t.Fatalf("derive key: %v", err)
	}
	return encodePasswordHash(pbkdf2Iterations, salt, key)
}

func TestVerifyPasswordAcceptsOnlyTheHashedPassword(t *testing.T) {
	encoded := hashForTest(t, testPassword)
	rows := []struct {
		name     string
		password string
		want     bool
	}{
		{name: "the hashed password", password: testPassword, want: true},
		{name: "another password", password: "correct horse batterz", want: false},
		{name: "the password with a trailing space", password: testPassword + " ", want: false},
	}

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			got, err := verifyPassword(encoded, row.password)
			if err != nil {
				t.Fatalf("verify: %v", err)
			}
			if got != row.want {
				t.Errorf("verify = %v, want %v", got, row.want)
			}
		})
	}
}

func TestVerifyPasswordRefusesMalformedHashes(t *testing.T) {
	validKey := bytes.Repeat([]byte{0x01}, keyBytes)
	validSalt := bytes.Repeat([]byte{0x02}, saltBytes)
	rows := []struct {
		name    string
		encoded string
	}{
		{name: "empty", encoded: ""},
		{name: "too few fields", encoded: "pbkdf2-sha256$600000$AAAA"},
		{name: "other scheme", encoded: "argon2id$600000$AAAA$AAAA"},
		{name: "iterations not a number", encoded: "pbkdf2-sha256$many$AAAA$AAAA"},
		{name: "salt not base64", encoded: "pbkdf2-sha256$600000$!!!!$AAAA"},
		{name: "salt of the wrong length", encoded: encodePasswordHash(pbkdf2Iterations, validSalt[:8], validKey)},
		{name: "key of the wrong length", encoded: encodePasswordHash(pbkdf2Iterations, validSalt, validKey[:16])},
	}

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			if _, err := verifyPassword(row.encoded, testPassword); err == nil {
				t.Errorf("verify of %q returned no error, want one", row.encoded)
			}
		})
	}
}
