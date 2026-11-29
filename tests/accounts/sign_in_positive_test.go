package accounts

import (
	"encoding/base64"
	"net/http"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"

	"roombooking/tests/testapp"
)

const (
	rawTokenBytes      = 32
	configuredZoneName = "America/Sao_Paulo"
)

func TestSignInAnswersTokenAndExpiryOneDayAheadInTheConfiguredZone(t *testing.T) {
	t.Parallel()
	location, err := time.LoadLocation(configuredZoneName)
	if err != nil {
		t.Fatalf("load zone %s: %v", configuredZoneName, err)
	}
	program := testapp.New(t, testapp.Options{Location: location})
	signUp(t, program.Server.URL, testEmail, testPassword)

	got := signIn(t, program.Server.URL, " ANN@example.com ", testPassword)

	if got.status != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}
	session := decodeSession(t, got)
	decoded, err := base64.RawURLEncoding.DecodeString(session.Token)
	if err != nil {
		t.Fatalf("token %q is not raw base64url: %v", session.Token, err)
	}
	if len(session.Token) != 43 || len(decoded) != rawTokenBytes {
		t.Errorf("token %q has %d characters and %d bytes, want 43 characters and %d bytes", session.Token, len(session.Token), len(decoded), rawTokenBytes)
	}
	expiresAt, err := time.Parse(time.RFC3339, session.ExpiresAt)
	if err != nil {
		t.Fatalf("expires_at %q is not RFC 3339: %v", session.ExpiresAt, err)
	}
	now := program.Clock.Now()
	if want := now.Add(sessionLifetime); !expiresAt.Equal(want) {
		t.Errorf("expires_at = %s, want %s", expiresAt, want)
	}
	_, gotOffset := expiresAt.Zone()
	_, wantOffset := now.In(location).Zone()
	if gotOffset != wantOffset {
		t.Errorf("expires_at %q has offset %d seconds, want the %s offset %d seconds", session.ExpiresAt, gotOffset, configuredZoneName, wantOffset)
	}
}

func TestSignInStoresOnlyTheTokenDigest(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	signUp(t, program.Server.URL, testEmail, testPassword)
	token := issuedToken(t, program.Server.URL, testEmail, testPassword)

	sessions := storedSessions(t, program.DatabasePath)

	if len(sessions) != 1 {
		t.Fatalf("sessions = %d rows, want 1", len(sessions))
	}
	if string(sessions[0].TokenHash) != string(tokenDigest(token)) {
		t.Errorf("stored token hash is not the SHA-256 of the token")
	}
	if strings.Contains(string(sessions[0].TokenHash), token) {
		t.Errorf("stored row contains the token text")
	}
}

func TestSignInRemovesOnlyThisPersonsExpiredSessions(t *testing.T) {
	t.Parallel()
	const otherEmail = "bob@example.com"
	program := testapp.New(t, testapp.Options{})
	signUp(t, program.Server.URL, testEmail, testPassword)
	signUp(t, program.Server.URL, otherEmail, testPassword)
	firstAnn := issuedToken(t, program.Server.URL, testEmail, testPassword)
	secondAnn := issuedToken(t, program.Server.URL, testEmail, testPassword)
	program.Clock.Set(program.Clock.Now().Add(25 * time.Hour))
	bob := issuedToken(t, program.Server.URL, otherEmail, testPassword)

	annNew := issuedToken(t, program.Server.URL, testEmail, testPassword)

	sessions := storedSessions(t, program.DatabasePath)
	if len(sessions) != 2 {
		t.Fatalf("sessions = %d rows, want 2 (ann's new one and bob's)", len(sessions))
	}
	for _, token := range []string{firstAnn, secondAnn} {
		if containsDigest(sessions, tokenDigest(token)) {
			t.Errorf("an expired session of ann is still stored")
		}
	}
	for _, token := range []string{annNew, bob} {
		if !containsDigest(sessions, tokenDigest(token)) {
			t.Errorf("a live session is missing from storage")
		}
	}
}

func containsDigest(sessions []sessionRow, digest []byte) bool {
	for _, session := range sessions {
		if string(session.TokenHash) == string(digest) {
			return true
		}
	}
	return false
}

func TestMeAnswersTheSignedInAccountForAnyCaseOfTheScheme(t *testing.T) {
	t.Parallel()
	schemes := []string{"Bearer", "bearer", "BEARER"}
	for _, scheme := range schemes {
		t.Run(scheme, func(t *testing.T) {
			t.Parallel()
			program := testapp.New(t, testapp.Options{})
			signUp(t, program.Server.URL, testEmail, testPassword)
			token := issuedToken(t, program.Server.URL, testEmail, testPassword)

			got := getMe(t, program.Server.URL, scheme+" "+token)

			if got.status != http.StatusOK {
				t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
			}
			me := decodeMe(t, got)
			if me.ID <= 0 || me.Email != testEmail || me.Role != "member" {
				t.Errorf("me = %+v, want a positive id, %s, member", me, testEmail)
			}
		})
	}
}

func TestSignOutEndsThatSessionAndKeepsTheOtherOne(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	signUp(t, program.Server.URL, testEmail, testPassword)
	signedOut := issuedToken(t, program.Server.URL, testEmail, testPassword)
	kept := issuedToken(t, program.Server.URL, testEmail, testPassword)

	deleted := signOut(t, program.Server.URL, bearer(signedOut))

	if deleted.status != http.StatusNoContent {
		t.Fatalf("sign out status = %d, want %d; body %s", deleted.status, http.StatusNoContent, deleted.body)
	}
	after := getMe(t, program.Server.URL, bearer(signedOut))
	if after.status != http.StatusUnauthorized {
		t.Fatalf("signed out token status = %d, want %d; body %s", after.status, http.StatusUnauthorized, after.body)
	}
	if code := decodeProblem(t, after).Code; code != "authorization_invalid" {
		t.Errorf("signed out token code = %q, want authorization_invalid", code)
	}
	if other := getMe(t, program.Server.URL, bearer(kept)); other.status != http.StatusOK {
		t.Errorf("second token status = %d, want %d; body %s", other.status, http.StatusOK, other.body)
	}
}
