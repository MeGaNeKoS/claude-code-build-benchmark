package accounts

import (
	"context"
	"crypto/pbkdf2"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
)

const (
	passwordAlgorithm        = "pbkdf2-hmac-sha256"
	passwordRounds           = 600000
	passwordSaltBytes        = 16
	concurrentPasswordHashes = 2
)

func (s *Service) derivePassword(ctx context.Context, password Password) (PasswordHash, error) {
	salt := make([]byte, passwordSaltBytes)
	if _, err := io.ReadFull(s.random, salt); err != nil {
		return PasswordHash{}, fmt.Errorf("read password salt: %w", err)
	}
	hash := PasswordHash{Algorithm: passwordAlgorithm, Rounds: passwordRounds, Salt: salt}
	digest, err := s.deriveDigest(ctx, password, hash)
	if err != nil {
		return PasswordHash{}, err
	}
	hash.Digest = digest
	return hash, nil
}

func (s *Service) deriveDigest(ctx context.Context, password Password, hash PasswordHash) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case s.hashSlots <- struct{}{}:
		defer func() { <-s.hashSlots }()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return pbkdf2.Key(sha256.New, string(password), hash.Salt, hash.Rounds, sha256.Size)
}

func (s *Service) passwordMatches(ctx context.Context, password Password, hash PasswordHash) (bool, error) {
	if hash.Algorithm != passwordAlgorithm || hash.Rounds != passwordRounds ||
		len(hash.Salt) != passwordSaltBytes || len(hash.Digest) != sha256.Size {
		return false, errors.New("stored password hash metadata is invalid")
	}
	digest, err := s.deriveDigest(ctx, password, hash)
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(digest, hash.Digest) == 1, nil
}

func dummyPasswordHash() PasswordHash {
	return PasswordHash{
		Algorithm: passwordAlgorithm, Rounds: passwordRounds,
		Salt: make([]byte, passwordSaltBytes), Digest: make([]byte, sha256.Size),
	}
}

func samePasswordHash(first, second PasswordHash) bool {
	return first.Algorithm == second.Algorithm && first.Rounds == second.Rounds &&
		subtle.ConstantTimeCompare(first.Salt, second.Salt) == 1 &&
		subtle.ConstantTimeCompare(first.Digest, second.Digest) == 1
}
