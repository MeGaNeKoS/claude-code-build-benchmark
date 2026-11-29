package accounts

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"roombooking/tests/testapp"
)

const (
	signInRefusedCode         = "invalid_credentials"
	authorizationRequiredCode = "authorization_required"
	authorizationInvalidCode  = "authorization_invalid"
	bearerChallengeHeader     = "Bearer"
	unknownToken              = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
)

func TestSignInRefusesWrongPasswordUnknownEmailAndMalformedEmailAlike(t *testing.T) {
	t.Parallel()
	rows := []struct {
		name     string
		email    string
		password string
	}{
		{name: "wrong password", email: testEmail, password: "wrong password text"},
		{name: "unknown email", email: "zed@example.com", password: testPassword},
		{name: "malformed email", email: "not an address", password: testPassword},
	}
	program := testapp.New(t, testapp.Options{})
	signUp(t, program.Server.URL, testEmail, testPassword)
	var baseline map[string]any

	for _, row := range rows {
		got := signIn(t, program.Server.URL, row.email, row.password)

		if got.status != http.StatusUnauthorized {
			t.Fatalf("%s: status = %d, want %d; body %s", row.name, got.status, http.StatusUnauthorized, got.body)
		}
		if challenge := got.header.Get("WWW-Authenticate"); challenge != bearerChallengeHeader {
			t.Errorf("%s: WWW-Authenticate = %q, want %q", row.name, challenge, bearerChallengeHeader)
		}
		if code := decodeProblem(t, got).Code; code != signInRefusedCode {
			t.Errorf("%s: code = %q, want %s", row.name, code, signInRefusedCode)
		}
		body := withoutPerRequestMembers(t, got.body)
		if baseline == nil {
			baseline = body
			continue
		}
		if !reflect.DeepEqual(body, baseline) {
			t.Errorf("%s: body = %v, want %v", row.name, body, baseline)
		}
	}
}

func withoutPerRequestMembers(t *testing.T, encoded []byte) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(encoded, &body); err != nil {
		t.Fatalf("decode problem body %s: %v", encoded, err)
	}
	delete(body, "instance")
	delete(body, "request_id")
	return body
}

const timingSamplesPerPath = 3

func TestSignInTakesAsLongForAnUnknownEmailAsForAWrongPassword(t *testing.T) {
	program := testapp.New(t, testapp.Options{})
	signUp(t, program.Server.URL, testEmail, testPassword)
	var wrongSamples, unknownSamples []time.Duration

	for range timingSamplesPerPath {
		wrong, wrongElapsed := timedSignIn(t, program.Server.URL, testEmail, wrongPassword)
		assertUnauthorized(t, wrong, signInRefusedCode)
		unknown, unknownElapsed := timedSignIn(t, program.Server.URL, "zed@example.com", testPassword)
		assertUnauthorized(t, unknown, signInRefusedCode)
		wrongSamples = append(wrongSamples, wrongElapsed)
		unknownSamples = append(unknownSamples, unknownElapsed)
	}

	fastestWrong, fastestUnknown := fastestOf(wrongSamples), fastestOf(unknownSamples)
	if fastestUnknown < fastestWrong/2 {
		t.Errorf("fastest unknown email took %s, fastest wrong password took %s; the unknown email must take at least half as long", fastestUnknown, fastestWrong)
	}
}

func TestMeRefusesMissingOrInvalidAuthorization(t *testing.T) {
	t.Parallel()
	rows := []struct {
		name          string
		authorization string
		wantCode      string
	}{
		{name: "no header", authorization: "", wantCode: authorizationRequiredCode},
		{name: "basic scheme", authorization: "Basic abc", wantCode: authorizationInvalidCode},
		{name: "scheme without token", authorization: "Bearer", wantCode: authorizationInvalidCode},
		{name: "token with a space", authorization: "Bearer a b", wantCode: authorizationInvalidCode},
		{name: "unknown token", authorization: bearer(unknownToken), wantCode: authorizationInvalidCode},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			program := testapp.New(t, testapp.Options{})

			got := getMe(t, program.Server.URL, row.authorization)

			assertUnauthorized(t, got, row.wantCode)
		})
	}
}

func TestMeRefusesATokenOnlyAfterItsLifetime(t *testing.T) {
	t.Parallel()
	rows := []struct {
		name      string
		elapsed   time.Duration
		wantState int
	}{
		{name: "one second before twenty four hours", elapsed: sessionLifetime - time.Second, wantState: http.StatusOK},
		{name: "twenty four hours", elapsed: sessionLifetime, wantState: http.StatusUnauthorized},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			program := testapp.New(t, testapp.Options{})
			signUp(t, program.Server.URL, testEmail, testPassword)
			token := issuedToken(t, program.Server.URL, testEmail, testPassword)
			program.Clock.Set(program.Clock.Now().Add(row.elapsed))

			got := getMe(t, program.Server.URL, bearer(token))

			if got.status != row.wantState {
				t.Fatalf("status = %d, want %d; body %s", got.status, row.wantState, got.body)
			}
			if row.wantState == http.StatusUnauthorized {
				assertUnauthorized(t, got, authorizationInvalidCode)
			}
		})
	}
}

func TestSignOutRefusesAMissingOrUnknownToken(t *testing.T) {
	t.Parallel()
	rows := []struct {
		name          string
		authorization string
		wantCode      string
	}{
		{name: "no header", authorization: "", wantCode: authorizationRequiredCode},
		{name: "unknown token", authorization: bearer(strings.Repeat("A", 43)), wantCode: authorizationInvalidCode},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			program := testapp.New(t, testapp.Options{})

			got := signOut(t, program.Server.URL, row.authorization)

			assertUnauthorized(t, got, row.wantCode)
		})
	}
}

func assertUnauthorized(t testing.TB, got reply, wantCode string) {
	t.Helper()
	if got.status != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusUnauthorized, got.body)
	}
	if challenge := got.header.Get("WWW-Authenticate"); challenge != bearerChallengeHeader {
		t.Errorf("WWW-Authenticate = %q, want %q", challenge, bearerChallengeHeader)
	}
	if code := decodeProblem(t, got).Code; code != wantCode {
		t.Errorf("code = %q, want %s", code, wantCode)
	}
}
