package booking

import (
	"context"
	"time"
)

type EntryExpiry struct {
	StartedBy time.Time
	Decide    func(entries []WaitingEntry) ([]WaitingEntry, error)
}

func (s *Service) ExpireStartedEntries(ctx context.Context) error {
	now := s.now()
	decide := func(entries []WaitingEntry) ([]WaitingEntry, error) {
		return expiredEntries(entries, now)
	}
	return s.store.ExpireEntries(ctx, EntryExpiry{StartedBy: now, Decide: decide})
}

func expiredEntries(entries []WaitingEntry, at time.Time) ([]WaitingEntry, error) {
	return endEntriesAs(entries, EntryExpired, at)
}
