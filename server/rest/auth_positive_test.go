package rest

import (
	"net/http"
	"testing"
)

func TestTokenSchemeMatchesIgnoringCase(t *testing.T) {
	rig := newAccountsRig(t)
	mustSignUp(t, rig.handler, testEmail, testPassword)
	token := mustSignIn(t, rig.handler, testEmail, testPassword)

	recorder := signOutWith(rig.handler, "bearer "+string(token))

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNoContent)
	}
}
