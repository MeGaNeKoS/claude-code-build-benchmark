package rest

import (
	"bytes"
	"net/http"
	"testing"
)

func TestBodyAtLimitIsReadInFull(t *testing.T) {
	handled := make(chan bodyReadResult, 1)
	server := newBodyLimitServer(t, handled)
	body := bytes.Repeat([]byte("a"), maxRequestBodyBytes)

	response, err := http.Post(server.URL, "application/octet-stream", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer closeBody(t, response.Body)

	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusNoContent)
	}
	result := <-handled
	if result.err != nil || result.size != maxRequestBodyBytes {
		t.Fatalf("read %d bytes, err %v; want %d bytes and no error", result.size, result.err, maxRequestBodyBytes)
	}
}
