package rest

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testOversizeBodyBytes = 70 << 10

func TestSignUpRefusesBodiesThatAreNotOneKnownObject(t *testing.T) {
	rig := newAccountsRig(t)
	rows := []struct {
		name string
		body string
	}{
		{name: "empty body", body: ""},
		{name: "malformed JSON", body: `{"email":`},
		{name: "field of the wrong type", body: `{"email":5,"password":"` + testPassword + `"}`},
		{name: "unknown field", body: `{"email":"` + testEmail + `","password":"` + testPassword + `","extra":1}`},
		{name: "data after the object", body: `{"email":"` + testEmail + `","password":"` + testPassword + `"} {}`},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			recorder := postJSON(rig.handler, testSignUpPath, row.body)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
			}
			if problem := decodeProblem(t, recorder.Body); problem.Code != "request_invalid" {
				t.Fatalf("code = %q, want request_invalid", problem.Code)
			}
		})
	}
}

func TestSignUpRefusesChunkedBodyOverTheLimitWith413(t *testing.T) {
	rig := newAccountsRig(t)
	server := httptest.NewServer(rig.handler)
	t.Cleanup(server.Close)
	oversize := io.MultiReader(
		strings.NewReader(`{"email":"`+testEmail+`","password":"`),
		strings.NewReader(strings.Repeat("a", testOversizeBodyBytes)),
		strings.NewReader(`"}`),
	)

	response, err := http.Post(server.URL+testSignUpPath, "application/json", oversize)
	if err != nil {
		t.Fatalf("post oversize body: %v", err)
	}
	defer closeBody(t, response.Body)

	if response.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusRequestEntityTooLarge)
	}
	if problem := decodeProblem(t, response.Body); problem.Code != "payload_too_large" {
		t.Fatalf("code = %q, want payload_too_large", problem.Code)
	}
}
