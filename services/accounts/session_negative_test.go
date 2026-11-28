package accounts

import (
	"context"
	"errors"
	"testing"
)

func TestAuthenticateRefusesWhatIsNotALiveSession(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore()
	clock := &testClock{current: testStart}
	service := newTestService(t, store, clock)
	account := mustSignUp(t, service, "ann@example.com", "correct horse battery")
	expiredToken, err := newToken(newTestRandom())
	if err != nil {
		t.Fatalf("newToken: %v", err)
	}
	store.storeSession(t, account, expiredToken, clock.current)
	unknownToken, err := newToken(newTestRandom())
	if err != nil {
		t.Fatalf("newToken: %v", err)
	}
	rows := []struct {
		name  string
		token Token
	}{
		{name: "expiry exactly now", token: expiredToken},
		{name: "unknown token", token: unknownToken},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			_, err := service.Authenticate(ctx, row.token)
			if !errors.Is(err, ErrUnauthenticated) {
				t.Fatalf("Authenticate error = %v, want ErrUnauthenticated", err)
			}
		})
	}
}

func TestAuthenticateRefusesWrongLengthWithoutAStoreCall(t *testing.T) {
	store := newFakeStore()
	service := newTestService(t, store, &testClock{current: testStart})

	_, err := service.Authenticate(context.Background(), "abc")

	if !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("Authenticate(\"abc\") error = %v, want ErrUnauthenticated", err)
	}
	if lookups := store.lookupCount(); lookups != 0 {
		t.Fatalf("store lookups = %d, want 0", lookups)
	}
}
