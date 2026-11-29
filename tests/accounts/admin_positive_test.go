package accounts

import (
	"net/http"
	"testing"

	"roombooking/tests/testapp"
)

func TestConfiguredAdminSignsInAndIsAdmin(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{AdminEmail: adminEmail, AdminPassword: adminPassword})

	got := signIn(t, program.Server.URL, adminEmail, adminPassword)

	if got.status != http.StatusCreated {
		t.Fatalf("sign in status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}
	if role := roleOf(t, program.Server.URL, decodeSession(t, got).Token); role != adminRole {
		t.Errorf("role = %q, want %q", role, adminRole)
	}
}

func TestRestartWithANewAdminPasswordReplacesTheOldOne(t *testing.T) {
	t.Parallel()
	first := testapp.New(t, testapp.Options{AdminEmail: adminEmail, AdminPassword: adminPassword})
	second := testapp.New(t, testapp.Options{
		DatabasePath:  first.DatabasePath,
		Clock:         first.Clock,
		AdminEmail:    adminEmail,
		AdminPassword: replacementPassword,
	})

	if got := signIn(t, second.Server.URL, adminEmail, replacementPassword); got.status != http.StatusCreated {
		t.Errorf("new password status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}
	assertUnauthorized(t, signIn(t, second.Server.URL, adminEmail, adminPassword), signInRefusedCode)
}

func TestRestartWithANewAdminEmailMovesTheAdminRole(t *testing.T) {
	t.Parallel()
	first := testapp.New(t, testapp.Options{AdminEmail: adminEmail, AdminPassword: adminPassword})
	oldToken := issuedToken(t, first.Server.URL, adminEmail, adminPassword)
	second := testapp.New(t, testapp.Options{
		DatabasePath:  first.DatabasePath,
		Clock:         first.Clock,
		AdminEmail:    replacementAdminEmail,
		AdminPassword: replacementPassword,
	})

	newToken := issuedToken(t, second.Server.URL, replacementAdminEmail, replacementPassword)
	if role := roleOf(t, second.Server.URL, newToken); role != adminRole {
		t.Errorf("new admin role = %q, want %q", role, adminRole)
	}
	if role := roleOf(t, second.Server.URL, oldToken); role != memberRole {
		t.Errorf("previous admin role = %q, want %q", role, memberRole)
	}
	if count := storedAdminCount(t, first.DatabasePath); count != 1 {
		t.Errorf("admins in database = %d, want 1", count)
	}
}

func TestMemberWhoseEmailIsTheConfiguredAdminEmailIsPromoted(t *testing.T) {
	t.Parallel()
	first := testapp.New(t, testapp.Options{})
	signUp(t, first.Server.URL, testEmail, testPassword)
	second := testapp.New(t, testapp.Options{
		DatabasePath:  first.DatabasePath,
		Clock:         first.Clock,
		AdminEmail:    "ANN@Example.com",
		AdminPassword: promotedAdminPassword,
	})

	assertUnauthorized(t, signIn(t, second.Server.URL, testEmail, testPassword), signInRefusedCode)
	token := issuedToken(t, second.Server.URL, testEmail, promotedAdminPassword)
	if role := roleOf(t, second.Server.URL, token); role != adminRole {
		t.Errorf("role = %q, want %q", role, adminRole)
	}
}
