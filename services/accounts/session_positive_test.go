package accounts

import (
	"context"
	"testing"
	"time"
)

func TestAuthenticateAcceptsLiveSessionAndSignOutEndsOnlyItsOwn(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore()
	clock := &testClock{current: testStart}
	service := newTestService(t, store, clock)
	account := mustSignUp(t, service, "ann@example.com", "correct horse battery")
	first := mustSignIn(t, service, "ann@example.com", "correct horse battery")
	second := mustSignIn(t, service, "ann@example.com", "correct horse battery")

	caller, err := service.Authenticate(ctx, first)
	if err != nil {
		t.Fatalf("Authenticate(first): %v", err)
	}
	if caller.ID != account.ID || caller.Email != "ann@example.com" || caller.Role != RoleMember {
		t.Fatalf("caller = %+v, want account %s as member", caller, account.ID)
	}

	if err := service.SignOut(ctx, first); err != nil {
		t.Fatalf("SignOut(first): %v", err)
	}
	if _, err := service.Authenticate(ctx, first); err == nil {
		t.Fatal("signed out token still authenticates")
	}
	if _, err := service.Authenticate(ctx, second); err != nil {
		t.Fatalf("other session after sign out: %v", err)
	}
}

func TestAuthenticateAcceptsSessionOneSecondBeforeExpiry(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore()
	clock := &testClock{current: testStart}
	service := newTestService(t, store, clock)
	account := mustSignUp(t, service, "ann@example.com", "correct horse battery")
	token, err := newToken(newTestRandom())
	if err != nil {
		t.Fatalf("newToken: %v", err)
	}
	store.storeSession(t, account, token, clock.current.Add(time.Second))

	if _, err := service.Authenticate(ctx, token); err != nil {
		t.Fatalf("Authenticate one second before expiry: %v", err)
	}
}

func TestEmailsByIDReturnsOnlyTheAskedAccounts(t *testing.T) {
	ctx := context.Background()
	store := newFakeStore()
	service := newTestService(t, store, &testClock{current: testStart})
	ann := mustSignUp(t, service, "ann@example.com", "correct horse battery")
	bob := mustSignUp(t, service, "bob@example.com", "correct horse battery")
	cy := mustSignUp(t, service, "cy@example.com", "correct horse battery")

	emails, err := service.EmailsByID(ctx, []AccountID{ann.ID, cy.ID})
	if err != nil {
		t.Fatalf("EmailsByID: %v", err)
	}
	if len(emails) != 2 || emails[ann.ID] != "ann@example.com" || emails[cy.ID] != "cy@example.com" {
		t.Fatalf("emails = %v, want ann and cy only", emails)
	}
	if _, present := emails[bob.ID]; present {
		t.Fatal("EmailsByID returned an account that was not asked for")
	}
}
