package accounts

import (
	"context"
	"testing"

	"roombooking/services/accounts"
)

func testAdmin(id accounts.AccountID, email accounts.Email, hash accounts.PasswordHash) accounts.Account {
	admin := testAccount(id, email)
	admin.Role = accounts.RoleAdmin
	admin.PasswordHash = hash
	return admin
}

func mustEnsureAdmin(t *testing.T, store *Store, admin accounts.Account) {
	t.Helper()
	if err := store.EnsureAdmin(context.Background(), admin); err != nil {
		t.Fatalf("EnsureAdmin(%s): %v", admin.Email, err)
	}
}

func mustAccountByEmail(t *testing.T, store *Store, email accounts.Email) accounts.Account {
	t.Helper()
	account, err := store.AccountByEmail(context.Background(), email)
	if err != nil {
		t.Fatalf("AccountByEmail(%s): %v", email, err)
	}
	return account
}

func TestEnsureAdminInsertsAdminWhenEmailIsNew(t *testing.T) {
	ts := openTestStore(t)
	admin := testAdmin("adm1", "admin@example.com", "hash-one")
	mustEnsureAdmin(t, ts.store, admin)

	got := mustAccountByEmail(t, ts.store, "admin@example.com")
	if got.ID != "adm1" || got.Role != accounts.RoleAdmin || got.PasswordHash != "hash-one" {
		t.Fatalf("stored account = %+v, want ID adm1, role admin, hash hash-one", got)
	}
}

func TestEnsureAdminUpdatesExistingAccountKeepingItsID(t *testing.T) {
	ts := openTestStore(t)
	mustCreateAccount(t, ts.store, testAccount("mem1", "ann@example.com"))
	mustEnsureAdmin(t, ts.store, testAdmin("new1", "ann@example.com", "hash-two"))

	got := mustAccountByEmail(t, ts.store, "ann@example.com")
	if got.ID != "mem1" || got.Role != accounts.RoleAdmin || got.PasswordHash != "hash-two" {
		t.Fatalf("stored account = %+v, want ID mem1, role admin, hash hash-two", got)
	}
	if _, err := ts.store.AccountByID(context.Background(), "new1"); err == nil {
		t.Fatal("a second account was stored for an email that already had one")
	}
}

func TestEnsureAdminDemotesEveryOtherAdmin(t *testing.T) {
	ts := openTestStore(t)
	mustEnsureAdmin(t, ts.store, testAdmin("old1", "old@example.com", "hash-old"))
	mustEnsureAdmin(t, ts.store, testAdmin("new1", "new@example.com", "hash-new"))

	if got := mustAccountByEmail(t, ts.store, "old@example.com"); got.Role != accounts.RoleMember {
		t.Fatalf("previous admin role = %q, want %q", got.Role, accounts.RoleMember)
	}
	if got := mustAccountByEmail(t, ts.store, "new@example.com"); got.Role != accounts.RoleAdmin {
		t.Fatalf("new admin role = %q, want %q", got.Role, accounts.RoleAdmin)
	}
}
