package testapp

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

const (
	signUpPath     = "/v1/accounts"
	signInPath     = "/v1/sessions"
	memberPassword = "member horse battery"
)

type sessionIssued struct {
	Token string `json:"token"`
}

func AdminToken(t testing.TB, baseURL string) string {
	t.Helper()
	return tokenFor(t, baseURL, defaultAdminEmail, defaultAdminPassword)
}

func MemberToken(t testing.TB, baseURL, email string) string {
	t.Helper()
	credentials := map[string]string{"email": email, "password": memberPassword}
	postJSON(t, baseURL+signUpPath, credentials, http.StatusCreated)
	return tokenFor(t, baseURL, email, memberPassword)
}

func tokenFor(t testing.TB, baseURL, email, password string) string {
	t.Helper()
	credentials := map[string]string{"email": email, "password": password}
	body := postJSON(t, baseURL+signInPath, credentials, http.StatusCreated)
	var issued sessionIssued
	if err := json.Unmarshal(body, &issued); err != nil {
		t.Fatalf("decode session for %s: %v", email, err)
	}
	return issued.Token
}

func postJSON(t testing.TB, url string, payload any, wantStatus int) []byte {
	t.Helper()
	encoded, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("encode request for %s: %v", url, err)
	}
	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, url, bytes.NewReader(encoded))
	if err != nil {
		t.Fatalf("build post %s: %v", url, err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("post %s: %v", url, err)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Errorf("close response from %s: %v", url, err)
		}
	}()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response from %s: %v", url, err)
	}
	if response.StatusCode != wantStatus {
		t.Fatalf("post %s: status = %d, want %d; body %s", url, response.StatusCode, wantStatus, body)
	}
	return body
}
