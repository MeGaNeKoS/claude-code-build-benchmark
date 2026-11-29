package accounts

import "context"

func (s *Service) EnsureAdmin(ctx context.Context, rawEmail, rawPassword string) error {
	email, err := parseCredentials(rawEmail, rawPassword)
	if err != nil {
		return err
	}
	hash, err := s.hashPassword(ctx, rawPassword)
	if err != nil {
		return err
	}
	return s.store.EnsureSoleAdmin(ctx, email, hash, s.clock())
}
