package accounts

import (
	"context"
	"strings"
	"testing"
)

func TestCheckPasswordLengthRefusesOutsideTwelveToOneHundredTwentyEightRunes(t *testing.T) {
	rows := []struct {
		name     string
		password string
	}{
		{name: "eleven characters", password: strings.Repeat("a", 11)},
		{name: "one hundred twenty nine characters", password: strings.Repeat("a", 129)},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			if err := checkPasswordLength(row.password); err == nil {
				t.Fatalf("checkPasswordLength accepted %d characters", len([]rune(row.password)))
			}
		})
	}
}

func TestVerifyPasswordRefusesMalformedStoredHash(t *testing.T) {
	malformed := []struct {
		name   string
		stored PasswordHash
	}{
		{name: "empty", stored: ""},
		{name: "wrong algorithm", stored: "md5$1000$AAAA$AAAA"},
		{name: "non-numeric iterations", stored: "pbkdf2-sha256$many$AAAA$AAAA"},
		{name: "bad base64 salt", stored: "pbkdf2-sha256$1000$!!!$AAAA"},
		{name: "missing field", stored: "pbkdf2-sha256$1000$AAAA"},
	}
	service := newTestService(t, newFakeStore(), &testClock{current: testStart})
	for _, row := range malformed {
		t.Run(row.name, func(t *testing.T) {
			matches, err := service.verifyPassword(context.Background(), row.stored, "correct horse battery")
			if err == nil {
				t.Fatalf("verify of malformed hash returned %v with no error", matches)
			}
		})
	}
}
