package accounts

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"time"
)

const (
	sessionLifetime = 24 * time.Hour
	tokenBytes      = 32
	tokenCharacters = 43
)

type Token struct {
	value string
}

func (t Token) Value() string {
	return t.value
}

func (t Token) String() string {
	return redactedValue
}

func (t Token) LogValue() slog.Value {
	return slog.StringValue(redactedValue)
}

type SessionKey string

type Session struct {
	Token     Token
	ExpiresAt time.Time
}

type NewSession struct {
	Key       SessionKey
	AccountID AccountID
	CreatedAt time.Time
	ExpiresAt time.Time
}

type SessionRecord struct {
	AccountID AccountID
	Email     Email
	ExpiresAt time.Time
}

type Caller struct {
	AccountID AccountID
	Email     Email
	Session   SessionKey
	IsAdmin   bool
}

type SignInInput struct {
	Email    string
	Password string
}

type Credentials struct {
	AccountID    AccountID
	PasswordHash PasswordHash
}

func newToken(random io.Reader) (Token, error) {
	raw := make([]byte, tokenBytes)
	if _, err := io.ReadFull(random, raw); err != nil {
		return Token{}, fmt.Errorf("read session token: %w", err)
	}
	return Token{value: base64.RawURLEncoding.EncodeToString(raw)}, nil
}

func sessionKeyOf(raw string) SessionKey {
	sum := sha256.Sum256([]byte(raw))
	return SessionKey(hex.EncodeToString(sum[:]))
}

func parseToken(raw string) (Token, bool) {
	if len(raw) != tokenCharacters {
		return Token{}, false
	}
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(raw)
	if err != nil || len(decoded) != tokenBytes {
		return Token{}, false
	}
	return Token{value: raw}, true
}

func isExpired(expiresAt, now time.Time) bool {
	return !expiresAt.After(now)
}
