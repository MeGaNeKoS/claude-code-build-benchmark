package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
)

func TestBinaryConfiguredAdminSignsIn(t *testing.T) {
	binary := buildServerBinary(t)
	environment := testEnvironment(testDatabasePath(t))
	child := startServer(t, binary, environment)

	listening := child.awaitLogLine(t, startupLimit, messageIs("listening"))
	address, _ := listening["addr"].(string)
	credentials := map[string]string{
		"email":    environment["ROOMBOOKING_ADMIN_EMAIL"],
		"password": environment["ROOMBOOKING_ADMIN_PASSWORD"],
	}
	if status := postJSON(t, "http://"+address+"/v1/sessions", credentials); status != http.StatusCreated {
		t.Fatalf("POST /v1/sessions = %d, want %d", status, http.StatusCreated)
	}
}

func postJSON(t *testing.T, url string, body any) int {
	t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("encode request body: %v", err)
	}
	response, err := http.Post(url, "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	defer closeBody(t, response.Body)
	return response.StatusCode
}
