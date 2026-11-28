package rest

import (
	"net/http"
	"strings"
	"testing"
)

const testUnknownTokenLength = 43

func TestSignOutRefusesMissingOrBadTokens(t *testing.T) {
	rows := []struct {
		name          string
		authorization func(t *testing.T, rig accountsRig) string
		code          string
	}{
		{
			name:          "no Authorization header",
			authorization: func(*testing.T, accountsRig) string { return "" },
			code:          "authorization_required",
		},
		{
			name: "scheme other than Bearer",
			authorization: func(t *testing.T, rig accountsRig) string {
				return "Basic " + string(mustSignIn(t, rig.handler, testEmail, testPassword))
			},
			code: "authorization_invalid",
		},
		{
			name:          "empty token",
			authorization: func(*testing.T, accountsRig) string { return "Bearer " },
			code:          "authorization_invalid",
		},
		{
			name: "unknown token",
			authorization: func(*testing.T, accountsRig) string {
				return "Bearer " + strings.Repeat("A", testUnknownTokenLength)
			},
			code: "authorization_invalid",
		},
		{
			name: "expired token",
			authorization: func(t *testing.T, rig accountsRig) string {
				token := mustSignIn(t, rig.handler, testEmail, testPassword)
				rig.clock.advance(testSessionExpired)
				return bearer(token)
			},
			code: "authorization_invalid",
		},
		{
			name: "signed out token",
			authorization: func(t *testing.T, rig accountsRig) string {
				token := mustSignIn(t, rig.handler, testEmail, testPassword)
				if recorder := signOutWith(rig.handler, bearer(token)); recorder.Code != http.StatusNoContent {
					t.Fatalf("setup sign out status = %d", recorder.Code)
				}
				return bearer(token)
			},
			code: "authorization_invalid",
		},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			rig := newAccountsRig(t)
			mustSignUp(t, rig.handler, testEmail, testPassword)

			recorder := signOutWith(rig.handler, row.authorization(t, rig))

			if recorder.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
			}
			if challenge := recorder.Header().Get("WWW-Authenticate"); challenge != "Bearer" {
				t.Fatalf("WWW-Authenticate = %q, want Bearer", challenge)
			}
			if problem := decodeProblem(t, recorder.Body); problem.Code != row.code {
				t.Fatalf("code = %q, want %q", problem.Code, row.code)
			}
		})
	}
}
