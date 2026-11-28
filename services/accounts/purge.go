package accounts

import (
	"context"
	"time"
)

func (s *Service) PurgeStale(ctx context.Context) error {
	return s.store.PurgeStale(ctx, purgeCutoffs(s.now()))
}

func purgeCutoffs(now time.Time) PurgeCutoffs {
	return PurgeCutoffs{
		SessionsExpiredBy:  now,
		FailuresAtOrBefore: now.Add(-signInWindow),
	}
}
