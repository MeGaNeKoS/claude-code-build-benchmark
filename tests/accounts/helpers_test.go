package accounts

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

const signUpPath = "/v1/accounts"

type reply struct {
	status int
	header http.Header
	body   []byte
}

type accountReply struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type problemReply struct {
	Code   string       `json:"code"`
	Errors []fieldReply `json:"errors"`
}

type fieldReply struct {
	Field  string `json:"field"`
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

func postSignUp(t testing.TB, baseURL string, body []byte) reply {
	t.Helper()
	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, baseURL+signUpPath, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("build POST %s: %v", signUpPath, err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("POST %s: %v", signUpPath, err)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	encoded, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read body of POST %s: %v", signUpPath, err)
	}
	return reply{status: response.StatusCode, body: encoded}
}

func signUpBody(t testing.TB, email, password string) []byte {
	t.Helper()
	encoded, err := json.Marshal(map[string]string{"email": email, "password": password})
	if err != nil {
		t.Fatalf("encode sign up body: %v", err)
	}
	return encoded
}

func decodeAccount(t testing.TB, got reply) accountReply {
	t.Helper()
	var account accountReply
	if err := json.Unmarshal(got.body, &account); err != nil {
		t.Fatalf("decode account body %s: %v", got.body, err)
	}
	return account
}

func decodeProblem(t testing.TB, got reply) problemReply {
	t.Helper()
	var problem problemReply
	if err := json.Unmarshal(got.body, &problem); err != nil {
		t.Fatalf("decode problem body %s: %v", got.body, err)
	}
	return problem
}
