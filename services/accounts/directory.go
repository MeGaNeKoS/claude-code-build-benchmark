package accounts

import "context"

func (s *Service) EmailsByID(ctx context.Context, ids []AccountID) (map[AccountID]Email, error) {
	if len(ids) == 0 {
		return map[AccountID]Email{}, nil
	}
	return s.store.EmailsByID(ctx, ids)
}
