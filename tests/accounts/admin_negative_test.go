package accounts

import (
	"net/http"
	"testing"

	"roombooking/tests/testapp"
)

func TestSignUpWithTheConfiguredAdminEmailIsEmailTaken(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{AdminEmail: adminEmail, AdminPassword: adminPassword})

	got := postSignUp(t, program.Server.URL, signUpBody(t, adminEmail, "any valid password"))

	if got.status != http.StatusConflict {
		t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusConflict, got.body)
	}
	if code := decodeProblem(t, got).Code; code != emailTakenCode {
		t.Errorf("code = %q, want %q", code, emailTakenCode)
	}
}
