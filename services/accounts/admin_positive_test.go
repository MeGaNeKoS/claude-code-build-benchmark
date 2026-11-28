package accounts

import (
	"context"
	"errors"
	"testing"
)

const (
	adminTestPassword     = "admin password one"
	adminReplacedPassword = "admin password two"
	memberTestPassword    = "member password one"
)

func storedAccount(t *testing.T, store *fakeStore, email Email) Account {
	t.Helper()
	account, err := store.AccountByEmail(context.Background(), email)
	if err != nil {
		t.Fatalf("AccountByEmail(%q): %v", email, err)
	}
	return account
}

func TestEnsureAdminCreatesAdminWhenEmailIsNew(t *testing.T) {
	store := newFakeStore()
	service := newTestService(t, store, &testClock{current: testStart})
	if err := service.EnsureAdmin(context.Background(), "Admin@Example.com", adminTestPassword); err != nil {
		t.Fatalf("EnsureAdmin: %v", err)
	}
	if role := storedAccount(t, store, "admin@example.com").Role; role != RoleAdmin {
		t.Fatalf("role = %q, want %q", role, RoleAdmin)
	}
	mustSignIn(t, service, "admin@example.com", adminTestPassword)
}

func TestEnsureAdminPromotesExistingAccountKeepingItsID(t *testing.T) {
	store := newFakeStore()
	service := newTestService(t, store, &testClock{current: testStart})
	member := mustSignUp(t, service, "ann@example.com", memberTestPassword)
	if err := service.EnsureAdmin(context.Background(), "ann@example.com", adminReplacedPassword); err != nil {
		t.Fatalf("EnsureAdmin: %v", err)
	}
	promoted := storedAccount(t, store, "ann@example.com")
	if promoted.ID != member.ID {
		t.Fatalf("ID = %q, want the member's %q", promoted.ID, member.ID)
	}
	if promoted.Role != RoleAdmin {
		t.Fatalf("role = %q, want %q", promoted.Role, RoleAdmin)
	}
	mustSignIn(t, service, "ann@example.com", adminReplacedPassword)
	if _, err := service.SignIn(context.Background(), "ann@example.com", memberTestPassword); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("SignIn with the replaced password: %v, want %v", err, ErrInvalidCredentials)
	}
}

func TestEnsureAdminDemotesEveryOtherAdmin(t *testing.T) {
	store := newFakeStore()
	service := newTestService(t, store, &testClock{current: testStart})
	if err := service.EnsureAdmin(context.Background(), "first@example.com", adminTestPassword); err != nil {
		t.Fatalf("EnsureAdmin first: %v", err)
	}
	if err := service.EnsureAdmin(context.Background(), "second@example.com", adminTestPassword); err != nil {
		t.Fatalf("EnsureAdmin second: %v", err)
	}
	if role := storedAccount(t, store, "first@example.com").Role; role != RoleMember {
		t.Fatalf("previous admin role = %q, want %q", role, RoleMember)
	}
	admins := store.accountsWithRole(RoleAdmin)
	if len(admins) != 1 || admins[0].Email != "second@example.com" {
		t.Fatalf("admins = %+v, want only second@example.com", admins)
	}
}

func TestEnsureAdminTwiceKeepsOneAdminWithSameID(t *testing.T) {
	store := newFakeStore()
	service := newTestService(t, store, &testClock{current: testStart})
	if err := service.EnsureAdmin(context.Background(), "admin@example.com", adminTestPassword); err != nil {
		t.Fatalf("EnsureAdmin first run: %v", err)
	}
	first := storedAccount(t, store, "admin@example.com")
	if err := service.EnsureAdmin(context.Background(), "admin@example.com", adminTestPassword); err != nil {
		t.Fatalf("EnsureAdmin second run: %v", err)
	}
	admins := store.accountsWithRole(RoleAdmin)
	if len(admins) != 1 {
		t.Fatalf("admin count = %d, want 1", len(admins))
	}
	if admins[0].ID != first.ID {
		t.Fatalf("admin ID = %q, want %q", admins[0].ID, first.ID)
	}
}
