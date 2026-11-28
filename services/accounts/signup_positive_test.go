package accounts

import (
	"context"
	"testing"
)

func TestSignUpStoresMemberAccountWithVerifiableHashAndOpensNoSession(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore()
	service := newTestService(t, store, &testClock{current: testStart})

	account, err := service.SignUp(ctx, " Ann@Example.COM ", "correct horse battery")
	if err != nil {
		t.Fatalf("SignUp: %v", err)
	}

	stored, err := store.AccountByEmail(ctx, "ann@example.com")
	if err != nil {
		t.Fatalf("AccountByEmail: %v", err)
	}
	if stored.ID != account.ID || stored.Role != RoleMember {
		t.Fatalf("stored account = %+v, returned %+v; want the same member account", stored, account)
	}
	if !account.CreatedAt.Equal(testStart) {
		t.Fatalf("CreatedAt = %v, want %v", account.CreatedAt, testStart)
	}
	matches, err := service.verifyPassword(ctx, stored.PasswordHash, "correct horse battery")
	if err != nil || !matches {
		t.Fatalf("stored hash verifies = %v, %v; want true, nil", matches, err)
	}
	if count := store.sessionCount(); count != 0 {
		t.Fatalf("sessions after sign up = %d, want 0", count)
	}
}
