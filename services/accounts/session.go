package accounts

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"time"
)

const (
	sessionLifetime = 24 * time.Hour
	tokenBytes      = 32
)

type Token string

type TokenHash string

type Session struct {
	Account   Account
	ExpiresAt time.Time
}

type NewSession struct {
	TokenHash TokenHash
	AccountID AccountID
	CreatedAt time.Time
	ExpiresAt time.Time
}

func newToken(random io.Reader) (Token, error) {
	raw := make([]byte, tokenBytes)
	if _, err := io.ReadFull(random, raw); err != nil {
		return "", fmt.Errorf("read token bytes: %w", err)
	}
	return Token(base64.RawURLEncoding.EncodeToString(raw)), nil
}

func hashToken(token Token) TokenHash {
	sum := sha256.Sum256([]byte(token))
	return TokenHash(hex.EncodeToString(sum[:]))
}

func sessionExpiry(signedInAt time.Time) time.Time {
	return signedInAt.Add(sessionLifetime)
}

func sessionExpired(session Session, now time.Time) bool {
	return !now.Before(session.ExpiresAt)
}
