package accounts

import (
	"crypto/sha256"
	"encoding/base64"
	"io"
)

const tokenBytes = 32

var tokenTextLength = base64.RawURLEncoding.EncodedLen(tokenBytes)

type Token string

type TokenHash [sha256.Size]byte

func newToken(random io.Reader) (Token, error) {
	raw := make([]byte, tokenBytes)
	if _, err := io.ReadFull(random, raw); err != nil {
		return "", err
	}
	return Token(base64.RawURLEncoding.EncodeToString(raw)), nil
}

func hashToken(token Token) TokenHash {
	return sha256.Sum256([]byte(token))
}

func isWellFormedToken(token Token) bool {
	return len(token) == tokenTextLength
}
