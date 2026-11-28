package rest

import (
	"io"
	"net/http"
	"testing"
)

func TestRecoveryCutsOffPanicAfterOutputStarted(t *testing.T) {
	logs := &syncBuffer{}
	server := newPanicTestServer(t, logs)

	response, err := http.Get(server.URL + "/cut")
	if err != nil {
		t.Fatalf("GET /cut: %v", err)
	}
	defer closeBody(t, response.Body)
	if _, readErr := io.ReadAll(response.Body); readErr == nil {
		t.Fatal("body read completed as a success after a panic")
	}
	if logs.String() == "" {
		t.Fatal("panic after output was not logged")
	}
}
