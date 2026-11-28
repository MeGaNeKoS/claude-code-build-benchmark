package rest

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func TestSignUpAnswers201WithMemberInConfiguredZone(t *testing.T) {
	zone := time.FixedZone("test-plus-nine", 9*60*60)
	rig := newAccountsRigInZone(t, zone)

	recorder := postJSON(rig.handler, testSignUpPath, credentialsBody(t, testEmail, testPassword))

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	var body map[string]any
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if len(body) != 4 {
		t.Fatalf("body = %v, want exactly id, email, role, created_at", body)
	}
	if id, _ := body["id"].(string); id == "" {
		t.Fatalf("id = %v, want a non-empty id", body["id"])
	}
	if body["email"] != testEmail || body["role"] != "member" {
		t.Fatalf("email = %v, role = %v", body["email"], body["role"])
	}
	if body["created_at"] != "2026-11-29T21:00:00+09:00" {
		t.Fatalf("created_at = %v, want 2026-11-29T21:00:00+09:00", body["created_at"])
	}
}

func TestSignUpIssuesNoTokenUntilSignIn(t *testing.T) {
	rig := newAccountsRig(t)
	mustSignUp(t, rig.handler, testEmail, testPassword)

	if token := mustSignIn(t, rig.handler, testEmail, testPassword); token == "" {
		t.Fatal("sign in after sign up returned an empty token")
	}
}
