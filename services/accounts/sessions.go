package accounts

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"time"
)

const (
	tokenBytes      = 32
	sessionLifetime = 24 * time.Hour
)

type BearerToken string

func ParseBearerToken(raw string) (BearerToken, error) {
	encoding := base64.RawURLEncoding.Strict()
	if len(raw) != encoding.EncodedLen(tokenBytes) {
		return "", ErrAuthorizationInvalid
	}
	if _, err := encoding.DecodeString(raw); err != nil {
		return "", ErrAuthorizationInvalid
	}
	return BearerToken(raw), nil
}

func (s *Service) newToken() (BearerToken, error) {
	var randomBytes [tokenBytes]byte
	if _, err := io.ReadFull(s.random, randomBytes[:]); err != nil {
		return "", fmt.Errorf("read bearer token randomness: %w", err)
	}
	return BearerToken(base64.RawURLEncoding.EncodeToString(randomBytes[:])), nil
}

func (s *Service) Authenticate(ctx context.Context, token BearerToken) (Principal, error) {
	digest := digestToken(token)
	actor, found, err := s.store.FindActor(ctx, digest, s.now())
	if err != nil {
		return Principal{}, err
	}
	if !found {
		return Principal{}, ErrAuthorizationInvalid
	}
	return Principal{Actor: actor, TokenDigest: digest}, nil
}

func (s *Service) SignOut(ctx context.Context, principal Principal) error {
	return s.store.Write(ctx, func(writer Writer) error {
		return writer.RevokeSession(principal.TokenDigest, s.now())
	})
}

func digestToken(token BearerToken) TokenDigest {
	return sha256.Sum256([]byte(token))
}
