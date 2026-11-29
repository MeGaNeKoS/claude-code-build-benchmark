package accounts

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

const (
	signInPath         = "/v1/sessions"
	currentSessionPath = "/v1/sessions/current"
	mePath             = "/v1/me"
	sessionLifetime    = 24 * time.Hour
	testEmail          = "ann@example.com"
	testPassword       = "correct horse battery"
)

type sessionReply struct {
	Token     string `json:"token"`
	ExpiresAt string `json:"expires_at"`
}

type meReply struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type sessionRow struct {
	UserID    int64
	TokenHash []byte
}

func sendRequest(t testing.TB, method, url string, body []byte, headers map[string]string) reply {
	t.Helper()
	request, err := http.NewRequestWithContext(context.Background(), method, url, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("build %s %s: %v", method, url, err)
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	encoded, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read body of %s %s: %v", method, url, err)
	}
	return reply{status: response.StatusCode, header: response.Header, body: encoded}
}

func signUp(t testing.TB, baseURL, email, password string) {
	t.Helper()
	got := postSignUp(t, baseURL, signUpBody(t, email, password))
	if got.status != http.StatusCreated {
		t.Fatalf("sign up %s: status = %d, want %d; body %s", email, got.status, http.StatusCreated, got.body)
	}
}

func signIn(t testing.TB, baseURL, email, password string) reply {
	t.Helper()
	return sendRequest(t, http.MethodPost, baseURL+signInPath, signUpBody(t, email, password), nil)
}

func issuedToken(t testing.TB, baseURL, email, password string) string {
	t.Helper()
	got := signIn(t, baseURL, email, password)
	if got.status != http.StatusCreated {
		t.Fatalf("sign in %s: status = %d, want %d; body %s", email, got.status, http.StatusCreated, got.body)
	}
	return decodeSession(t, got).Token
}

func getMe(t testing.TB, baseURL, authorization string) reply {
	t.Helper()
	return sendRequest(t, http.MethodGet, baseURL+mePath, nil, authorizationHeader(authorization))
}

func signOut(t testing.TB, baseURL, authorization string) reply {
	t.Helper()
	return sendRequest(t, http.MethodDelete, baseURL+currentSessionPath, nil, authorizationHeader(authorization))
}

func authorizationHeader(authorization string) map[string]string {
	if authorization == "" {
		return nil
	}
	return map[string]string{"Authorization": authorization}
}

func bearer(token string) string {
	return "Bearer " + token
}

func decodeSession(t testing.TB, got reply) sessionReply {
	t.Helper()
	var session sessionReply
	if err := json.Unmarshal(got.body, &session); err != nil {
		t.Fatalf("decode session body %s: %v", got.body, err)
	}
	return session
}

func decodeMe(t testing.TB, got reply) meReply {
	t.Helper()
	var me meReply
	if err := json.Unmarshal(got.body, &me); err != nil {
		t.Fatalf("decode me body %s: %v", got.body, err)
	}
	return me
}

func tokenDigest(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func storedSessions(t testing.TB, databasePath string) []sessionRow {
	t.Helper()
	database, err := sql.Open("sqlite", databasePath)
	if err != nil {
		t.Fatalf("open database %s: %v", databasePath, err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	}()
	rows, err := database.QueryContext(context.Background(), "SELECT user_id, token_hash FROM sessions ORDER BY id")
	if err != nil {
		t.Fatalf("read sessions: %v", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			t.Errorf("close session rows: %v", err)
		}
	}()
	var sessions []sessionRow
	for rows.Next() {
		var session sessionRow
		if err := rows.Scan(&session.UserID, &session.TokenHash); err != nil {
			t.Fatalf("scan session row: %v", err)
		}
		sessions = append(sessions, session)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate session rows: %v", err)
	}
	return sessions
}
