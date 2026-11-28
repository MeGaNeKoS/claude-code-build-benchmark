package accounts

import (
	"context"
	"errors"
	"testing"

	"roombooking/services/accounts"
)

func TestSessionByUnknownHashReturnsNotFound(t *testing.T) {
	ts := openTestStore(t)

	_, err := ts.store.SessionByTokenHash(context.Background(), accounts.TokenHash{9})

	if !errors.Is(err, accounts.ErrSessionNotFound) {
		t.Fatalf("error = %v, want ErrSessionNotFound", err)
	}
}

func TestDeleteUnknownSessionReturnsNil(t *testing.T) {
	ts := openTestStore(t)

	if err := ts.store.DeleteSession(context.Background(), accounts.TokenHash{9}); err != nil {
		t.Fatalf("DeleteSession(unknown) = %v, want nil", err)
	}
}
