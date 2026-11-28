package rest

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEveryResponseCarriesFreshRequestID(t *testing.T) {
	handler, _ := newTestHandler(NewReadiness(passingCheck))

	first := serve(handler, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	second := serve(handler, httptest.NewRequest(http.MethodGet, "/nope", nil))

	firstID := first.Header().Get(requestIDHeader)
	secondID := second.Header().Get(requestIDHeader)
	if firstID == "" || secondID == "" {
		t.Fatalf("X-Request-Id missing: first %q, second %q", firstID, secondID)
	}
	if firstID == secondID {
		t.Fatalf("both responses carry %q", firstID)
	}
	if problem := decodeProblem(t, second.Body); problem.RequestID != secondID {
		t.Fatalf("body request_id = %q, header = %q", problem.RequestID, secondID)
	}
}
