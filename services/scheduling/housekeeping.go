package scheduling

import (
	"context"
	"time"
)

func (s *Service) NextSlotBoundary(after time.Time) time.Time {
	_, offset := after.In(s.location).Zone()
	wallClock := after.Add(time.Duration(offset) * time.Second)
	nextWallClock := wallClock.Truncate(time.Hour).Add(time.Hour)
	return nextWallClock.Add(-time.Duration(offset) * time.Second)
}

func (s *Service) ExpireStartedWaiting(ctx context.Context) (int64, error) {
	now := s.now()
	return s.store.ExpireWaitingStartedBy(ctx, now, now)
}
