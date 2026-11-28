package rest

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"testing"
)

func TestDeclaredOversizeBodyIsRefusedBeforeHandler(t *testing.T) {
	handled := make(chan bodyReadResult, 1)
	server := newBodyLimitServer(t, handled)
	body := bytes.Repeat([]byte("a"), maxRequestBodyBytes+1)

	response, err := http.Post(server.URL, "application/octet-stream", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer closeBody(t, response.Body)

	if response.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusRequestEntityTooLarge)
	}
	if problem := decodeProblem(t, response.Body); problem.Code != "payload_too_large" {
		t.Fatalf("code = %q, want payload_too_large", problem.Code)
	}
	select {
	case <-handled:
		t.Fatal("handler ran for a declared oversize body")
	default:
	}
}

func TestUndeclaredOversizeBodyReadFailsWithMaxBytesError(t *testing.T) {
	handled := make(chan bodyReadResult, 1)
	server := newBodyLimitServer(t, handled)
	body := io.MultiReader(bytes.NewReader(bytes.Repeat([]byte("a"), maxRequestBodyBytes+1)))

	response, err := http.Post(server.URL, "application/octet-stream", body)
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer closeBody(t, response.Body)

	result := <-handled
	var maxBytesErr *http.MaxBytesError
	if !errors.As(result.err, &maxBytesErr) {
		t.Fatalf("read error = %v, want *http.MaxBytesError", result.err)
	}
}
