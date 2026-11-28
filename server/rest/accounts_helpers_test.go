package rest

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"roombooking/infrastructure/sqlite"
	accountsrepo "roombooking/repositories/accounts"
	"roombooking/services/accounts"
)

const (
	testHashIterations = 1000
	testHashSlots      = 1
	testEmail          = "ann@example.com"
	testPassword       = "correct horse battery"
	testSignUpPath     = "/v1/accounts"
	testSignInPath     = "/v1/sessions"
	testSignOutPath    = "/v1/sessions/current"
	testSessionExpired = 25 * time.Hour
)

var testStart = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

type testClock struct {
	current time.Time
}

func (c *testClock) now() time.Time {
	return c.current
}

func (c *testClock) advance(by time.Duration) {
	c.current = c.current.Add(by)
}

type accountsRig struct {
	handler http.Handler
	clock   *testClock
}

func newAccountsRig(t *testing.T) accountsRig {
	t.Helper()
	return newAccountsRigInZone(t, time.UTC)
}

func newAccountsRigInZone(t *testing.T, location *time.Location) accountsRig {
	t.Helper()
	db, err := sqlite.Open(context.Background(), filepath.Join(t.TempDir(), "rest.db"))
	if err != nil {
		t.Fatalf("sqlite.Open: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})
	clock := &testClock{current: testStart}
	service, err := accounts.NewService(accounts.Deps{
		Store:          accountsrepo.New(db),
		Now:            clock.now,
		Random:         rand.Reader,
		HashIterations: testHashIterations,
		HashSlots:      testHashSlots,
	})
	if err != nil {
		t.Fatalf("accounts.NewService: %v", err)
	}
	handler := NewHandler(Dependencies{
		Logger:    newJSONLogger(io.Discard),
		Readiness: NewReadiness(passingCheck),
		Location:  location,
		Accounts:  service,
	})
	return accountsRig{handler: handler, clock: clock}
}

func credentialsBody(t *testing.T, email, password string) string {
	t.Helper()
	data, err := json.Marshal(map[string]string{"email": email, "password": password})
	if err != nil {
		t.Fatalf("marshal credentials: %v", err)
	}
	return string(data)
}

func postJSON(handler http.Handler, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	return serve(handler, request)
}

func signOutWith(handler http.Handler, authorization string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodDelete, testSignOutPath, nil)
	if authorization != "" {
		request.Header.Set("Authorization", authorization)
	}
	return serve(handler, request)
}

func bearer(token accounts.Token) string {
	return "Bearer " + string(token)
}

func mustSignUp(t *testing.T, handler http.Handler, email, password string) {
	t.Helper()
	recorder := postJSON(handler, testSignUpPath, credentialsBody(t, email, password))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("sign up status = %d, body %s", recorder.Code, recorder.Body.String())
	}
}

func mustSignIn(t *testing.T, handler http.Handler, email, password string) accounts.Token {
	t.Helper()
	recorder := postJSON(handler, testSignInPath, credentialsBody(t, email, password))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("sign in status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	var body tokenResponse
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode token body: %v", err)
	}
	return body.Token
}

func fieldCodesOf(fieldErrors []FieldError) []string {
	codes := make([]string, 0, len(fieldErrors))
	for _, fieldError := range fieldErrors {
		codes = append(codes, fieldError.Field+":"+fieldError.Code)
	}
	return codes
}
