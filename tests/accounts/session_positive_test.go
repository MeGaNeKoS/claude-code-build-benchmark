package accounts_test

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"testing"
	"time"

	"roombooking/tests/harness"
)

const (
	anaEmailUpperCase    = "ANA@Example.com"
	sessionLifetime      = 24 * time.Hour
	expiresAtStartPlus24 = "2027-01-05T08:00:00+01:00"
	tokenCharacters      = 43
	meBookingsPath       = "/me/bookings"
	currentSessionPath   = "/sessions/current"
)

func signedUpInstance(t *testing.T) *harness.Instance {
	t.Helper()
	instance := harness.Start(t, harness.Options{})
	instance.SignUp(t, anaEmail, anaPassword)
	return instance
}

func signInRequest(t *testing.T, instance *harness.Instance, email, password string) harness.Response {
	t.Helper()
	body := harness.JSONBody(t, map[string]string{"email": email, "password": password})
	return instance.Do(t, harness.Request{Method: http.MethodPost, Path: "/sessions", Body: body})
}

func listBookingsWith(t *testing.T, instance *harness.Instance, token string) harness.Response {
	t.Helper()
	return instance.Do(t, harness.Request{Method: http.MethodGet, Path: meBookingsPath, Authorization: harness.Bearer(token)})
}

func TestSignInIssuesTokenExpiringIn24HoursThatListsBookings(t *testing.T) {
	instance := signedUpInstance(t)
	var session struct {
		Token     string `json:"token"`
		ExpiresAt string `json:"expires_at"`
	}
	signInRequest(t, instance, anaEmailUpperCase, anaPassword).RequireStatus(t, http.StatusCreated).Decode(t, &session)
	if len(session.Token) != tokenCharacters {
		t.Errorf("token has %d characters, want %d", len(session.Token), tokenCharacters)
	}
	if session.ExpiresAt != expiresAtStartPlus24 {
		t.Errorf("expires_at %q, want %q", session.ExpiresAt, expiresAtStartPlus24)
	}
	listBookingsWith(t, instance, session.Token).RequireStatus(t, http.StatusOK)
}

func TestSessionStoresOnlyTokenHash(t *testing.T) {
	instance := signedUpInstance(t)
	var session struct {
		Token string `json:"token"`
	}
	signInRequest(t, instance, anaEmail, anaPassword).RequireStatus(t, http.StatusCreated).Decode(t, &session)
	rows := instance.SessionRows(t)
	if len(rows) != 1 {
		t.Fatalf("sessions table holds %d rows, want 1", len(rows))
	}
	sum := sha256.Sum256([]byte(session.Token))
	if want := hex.EncodeToString(sum[:]); rows[0][0] != want {
		t.Errorf("token_hash %q, want the lowercase hex SHA-256 of the token %q", rows[0][0], want)
	}
	for _, column := range rows[0] {
		if strings.Contains(column, session.Token) {
			t.Errorf("a column of the session row holds the token: %q", column)
		}
	}
}

func TestSignOutLeavesAnotherSessionOfTheAccountWorking(t *testing.T) {
	instance := signedUpInstance(t)
	var signedOut, other struct {
		Token string `json:"token"`
	}
	signInRequest(t, instance, anaEmail, anaPassword).RequireStatus(t, http.StatusCreated).Decode(t, &signedOut)
	signInRequest(t, instance, anaEmail, anaPassword).RequireStatus(t, http.StatusCreated).Decode(t, &other)
	instance.Do(t, harness.Request{Method: http.MethodDelete, Path: currentSessionPath, Authorization: harness.Bearer(signedOut.Token)}).RequireStatus(t, http.StatusNoContent)
	listBookingsWith(t, instance, other.Token).RequireStatus(t, http.StatusOK)
}

func TestSessionStaysValidOneSecondBeforeExpiry(t *testing.T) {
	instance := signedUpInstance(t)
	var session struct {
		Token string `json:"token"`
	}
	signInRequest(t, instance, anaEmail, anaPassword).RequireStatus(t, http.StatusCreated).Decode(t, &session)
	instance.Clock.Advance(sessionLifetime - time.Second)
	listBookingsWith(t, instance, session.Token).RequireStatus(t, http.StatusOK)
}
