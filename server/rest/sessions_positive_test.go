package rest

import (
	"net/http"
	"testing"
)

func TestSignOutEndsTheSignedInSession(t *testing.T) {
	rig := newAccountsRig(t)
	mustSignUp(t, rig.handler, testEmail, testPassword)
	token := mustSignIn(t, rig.handler, testEmail, testPassword)

	recorder := signOutWith(rig.handler, bearer(token))

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("sign out status = %d, want %d", recorder.Code, http.StatusNoContent)
	}
}

func TestSignOutEndsOnlyThePresentingToken(t *testing.T) {
	rig := newAccountsRig(t)
	mustSignUp(t, rig.handler, testEmail, testPassword)
	first := mustSignIn(t, rig.handler, testEmail, testPassword)
	second := mustSignIn(t, rig.handler, testEmail, testPassword)

	if recorder := signOutWith(rig.handler, bearer(first)); recorder.Code != http.StatusNoContent {
		t.Fatalf("first sign out status = %d, want %d", recorder.Code, http.StatusNoContent)
	}
	if recorder := signOutWith(rig.handler, bearer(first)); recorder.Code != http.StatusUnauthorized {
		t.Fatalf("reused first token status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
	if recorder := signOutWith(rig.handler, bearer(second)); recorder.Code != http.StatusNoContent {
		t.Fatalf("second sign out status = %d, want %d", recorder.Code, http.StatusNoContent)
	}
}
