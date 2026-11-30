package harness

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

const (
	jsonContentType = "application/json"
	requestIDHeader = "X-Request-Id"
)

type Request struct {
	Method        string
	Path          string
	Authorization string
	Body          string
}

type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

func Bearer(token string) string {
	return "Bearer " + token
}

func JSONBody(t *testing.T, value any) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("encode JSON body: %v", err)
	}
	return string(encoded)
}

func (i *Instance) Do(t *testing.T, request Request) Response {
	t.Helper()
	httpRequest, err := http.NewRequest(request.Method, i.URL+request.Path, strings.NewReader(request.Body))
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	if request.Body != "" {
		httpRequest.Header.Set("Content-Type", jsonContentType)
	}
	if request.Authorization != "" {
		httpRequest.Header.Set("Authorization", request.Authorization)
	}
	httpResponse, err := http.DefaultClient.Do(httpRequest)
	if err != nil {
		t.Fatalf("%s %s: %v", request.Method, request.Path, err)
	}
	body, err := io.ReadAll(httpResponse.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}
	if err := httpResponse.Body.Close(); err != nil {
		t.Fatalf("close response body: %v", err)
	}
	return Response{Status: httpResponse.StatusCode, Header: httpResponse.Header, Body: body}
}

func (r Response) RequestID() string {
	return r.Header.Get(requestIDHeader)
}

func (i *Instance) SignUp(t *testing.T, email, password string) {
	t.Helper()
	body := JSONBody(t, map[string]string{"email": email, "password": password})
	response := i.Do(t, Request{Method: http.MethodPost, Path: "/accounts", Body: body})
	if response.Status != http.StatusCreated {
		t.Fatalf("sign up %s: status %d, want 201: %s", email, response.Status, response.Body)
	}
}

func (i *Instance) SignIn(t *testing.T, email, password string) string {
	t.Helper()
	body := JSONBody(t, map[string]string{"email": email, "password": password})
	response := i.Do(t, Request{Method: http.MethodPost, Path: "/sessions", Body: body})
	if response.Status != http.StatusCreated {
		t.Fatalf("sign in %s: status %d, want 201: %s", email, response.Status, response.Body)
	}
	return response.Token(t)
}

func (i *Instance) AdminToken(t *testing.T) string {
	t.Helper()
	return i.SignIn(t, AdminEmail, AdminPassword)
}
