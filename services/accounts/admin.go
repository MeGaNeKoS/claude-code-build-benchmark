package accounts

import "context"

func (s *Service) ProvisionAdmin(ctx context.Context, credentials Credentials) error {
	admin, found, err := s.store.FindAdmin(ctx)
	if err != nil {
		return err
	}
	if found && admin.Account.Email != credentials.email {
		return errAdminEmailMismatch
	}
	hash, err := s.adminReplacement(ctx, credentials.password, admin, found)
	if err != nil {
		return err
	}
	return s.store.Write(ctx, func(writer Writer) error {
		current, exists, err := writer.FindAdmin()
		if err != nil {
			return err
		}
		if exists && current.Account.Email != credentials.email {
			return errAdminEmailMismatch
		}
		if found != exists || (exists && !samePasswordHash(current.Hash, admin.Hash)) {
			return errAdminChanged
		}
		if !exists {
			return createAdmin(writer, credentials.email, *hash)
		}
		if hash == nil {
			return nil
		}
		return writer.RotateAdmin(admin.Account.ID, *hash, s.now())
	})
}

func (s *Service) adminReplacement(ctx context.Context, password Password, admin Identity, found bool) (*PasswordHash, error) {
	if found {
		matches, err := s.passwordMatches(ctx, password, admin.Hash)
		if err != nil || matches {
			return nil, err
		}
	}
	hash, err := s.derivePassword(ctx, password)
	return &hash, err
}

func createAdmin(writer Writer, email Email, hash PasswordHash) error {
	_, occupied, err := writer.FindIdentity(email)
	if err != nil {
		return err
	}
	if occupied {
		return errAdminMemberCollision
	}
	return writer.CreateAdmin(email, hash)
}
