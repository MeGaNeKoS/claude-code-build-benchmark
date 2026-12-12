package accounts

import (
	"context"
	"crypto/pbkdf2"
	"crypto/sha256"
	"fmt"
	"io"
)

const (
	passwordAlgorithm        = "pbkdf2-hmac-sha256"
	passwordRounds           = 600000
	passwordSaltBytes        = 16
	concurrentPasswordHashes = 2
)

type Store interface {
	CreateMember(context.Context, Email, PasswordHash) (ID, error)
}

type Service struct {
	store     Store
	random    io.Reader
	hashSlots chan struct{}
}

func New(store Store, random io.Reader) *Service {
	return &Service{store: store, random: random, hashSlots: make(chan struct{}, concurrentPasswordHashes)}
}

func (s *Service) Signup(ctx context.Context, credentials Credentials) (Account, error) {
	hash, err := s.derivePassword(ctx, credentials.password)
	if err != nil {
		return Account{}, err
	}
	id, err := s.store.CreateMember(ctx, credentials.email, hash)
	if err != nil {
		return Account{}, err
	}
	return Account{ID: id, Email: credentials.email, Role: RoleMember}, nil
}

func (s *Service) derivePassword(ctx context.Context, password Password) (PasswordHash, error) {
	salt := make([]byte, passwordSaltBytes)
	if _, err := io.ReadFull(s.random, salt); err != nil {
		return PasswordHash{}, fmt.Errorf("read password salt: %w", err)
	}
	digest, err := s.deriveDigest(ctx, password, salt, passwordRounds)
	if err != nil {
		return PasswordHash{}, err
	}
	return PasswordHash{Algorithm: passwordAlgorithm, Rounds: passwordRounds, Salt: salt, Digest: digest}, nil
}

func (s *Service) deriveDigest(ctx context.Context, password Password, salt []byte, rounds int) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case s.hashSlots <- struct{}{}:
		defer func() { <-s.hashSlots }()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return pbkdf2.Key(sha256.New, string(password), salt, rounds, sha256.Size)
}
