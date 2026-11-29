package accounts

import (
	"context"
	"errors"
	"testing"
	"time"
)

const (
	hashLimitObserveWindow = 200 * time.Millisecond
	hashLimitReturnLimit   = 5 * time.Second
)

func TestHashLimiterAdmitsFourAndBlocksTheFifthUntilARelease(t *testing.T) {
	limiter := newHashLimiter(passwordHashLimit)
	for range passwordHashLimit {
		if err := limiter.acquire(context.Background()); err != nil {
			t.Fatalf("acquire within the limit: %v", err)
		}
	}

	fifth := make(chan error, 1)
	go func() {
		fifth <- limiter.acquire(context.Background())
	}()
	select {
	case err := <-fifth:
		t.Fatalf("fifth acquire returned %v before a release, want it to wait", err)
	case <-time.After(hashLimitObserveWindow):
	}

	limiter.release()
	select {
	case err := <-fifth:
		if err != nil {
			t.Errorf("fifth acquire after a release: %v", err)
		}
	case <-time.After(hashLimitReturnLimit):
		t.Fatalf("fifth acquire did not return within %s of a release", hashLimitReturnLimit)
	}
}

func TestHashLimiterReturnsTheContextErrorToAWaiterWhoseContextEnds(t *testing.T) {
	limiter := newHashLimiter(passwordHashLimit)
	for range passwordHashLimit {
		if err := limiter.acquire(context.Background()); err != nil {
			t.Fatalf("acquire within the limit: %v", err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := limiter.acquire(ctx)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("acquire with a cancelled context = %v, want context.Canceled", err)
	}
}
