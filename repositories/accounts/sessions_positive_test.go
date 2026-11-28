package accounts

import (
	"context"
	"reflect"
	"testing"
	"time"

	"roombooking/services/accounts"
)

func TestSessionRoundTripsEveryField(t *testing.T) {
	ts := openTestStore(t)
	mustCreateAccount(t, ts.store, testAccount("acc1", "ann@example.com"))
	want := accounts.Session{
		TokenHash: accounts.TokenHash{1, 2, 3},
		AccountID: "acc1",
		ExpiresAt: testInstant.Add(24 * time.Hour),
	}
	if err := ts.store.CreateSession(context.Background(), want); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	got, err := ts.store.SessionByTokenHash(context.Background(), want.TokenHash)

	if err != nil {
		t.Fatalf("SessionByTokenHash: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("SessionByTokenHash = %+v, want %+v", got, want)
	}
}

func TestDeleteSessionLeavesAnotherSessionOfTheSameAccount(t *testing.T) {
	ts := openTestStore(t)
	mustCreateAccount(t, ts.store, testAccount("acc1", "ann@example.com"))
	first := accounts.TokenHash{1}
	second := accounts.TokenHash{2}
	for _, hash := range []accounts.TokenHash{first, second} {
		if err := ts.store.CreateSession(context.Background(), accounts.Session{TokenHash: hash, AccountID: "acc1", ExpiresAt: testInstant}); err != nil {
			t.Fatalf("CreateSession: %v", err)
		}
	}

	if err := ts.store.DeleteSession(context.Background(), first); err != nil {
		t.Fatalf("DeleteSession: %v", err)
	}

	if _, err := ts.store.SessionByTokenHash(context.Background(), second); err != nil {
		t.Fatalf("other session after delete: %v", err)
	}
}
