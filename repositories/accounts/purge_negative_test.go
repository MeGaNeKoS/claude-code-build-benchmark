package accounts

import (
	"context"
	"errors"
	"testing"

	"roombooking/services/accounts"
)

func TestPurgeStaleReturnsStorageBusyWhileAnotherWriterHoldsTheLock(t *testing.T) {
	ts := openTestStore(t)
	mustCreateAccount(t, ts.store, testAccount("acc1", "ann@example.com"))
	insertSessionExpiringAt(t, ts, accounts.TokenHash{1}, purgeTestNow.Add(-1))
	holdWriteLock(t, ts.path)
	ctx, cancel := context.WithTimeout(context.Background(), testHeldWriteLimit)
	defer cancel()

	err := ts.store.PurgeStale(ctx, purgeTestCutoffs())

	if !errors.Is(err, accounts.ErrStorageBusy) {
		t.Fatalf("PurgeStale error = %v, want ErrStorageBusy", err)
	}
}
