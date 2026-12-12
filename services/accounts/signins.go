package accounts

import (
	"context"
	"sync"
	"time"
)

const (
	failureLimit = 5
	window       = 15 * time.Minute
)

type signIns struct{ active sync.Map }

func (a *signIns) lock(ctx context.Context, email Email) (func(), error) {
	done := make(chan struct{})
	for {
		current, busy := a.active.LoadOrStore(email, done)
		if !busy {
			return func() { a.active.Delete(email); close(done) }, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-current.(chan struct{}):
		}
	}
}

type Blocked struct{ RetryAfter time.Duration }

func (b *Blocked) Error() string {
	return "Too many failed sign ins. Wait until the oldest failure expires."
}

type Failures struct {
	Count  int
	Oldest time.Time
}

func (f Failures) check(now time.Time) error {
	if f.Count >= failureLimit {
		return &Blocked{RetryAfter: f.Oldest.Add(window).Sub(now)}
	}
	return nil
}

type Cutoffs struct {
	Now, Failure time.Time
}

func cutoffs(now time.Time) Cutoffs { return Cutoffs{Now: now, Failure: now.Add(-window)} }
