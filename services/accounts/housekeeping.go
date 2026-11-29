package accounts

import "context"

func (s *Service) DeleteExpiredSessions(ctx context.Context) (int64, error) {
	return s.store.DeleteSessionsExpiredBy(ctx, s.now())
}

func (s *Service) DeleteStaleSignInFailures(ctx context.Context) (int64, error) {
	return s.store.DeleteSignInFailuresBefore(ctx, s.now().Add(-failedSignInWindow))
}
