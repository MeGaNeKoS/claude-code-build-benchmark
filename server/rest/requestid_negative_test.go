package rest

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIncomingRequestIDIsIgnored(t *testing.T) {
	handler, _ := newTestHandler(NewReadiness(passingCheck))
	request := httptest.NewRequest(http.MethodGet, "/nope", nil)
	request.Header.Set(requestIDHeader, "injected")

	recorder := serve(handler, request)

	responseID := recorder.Header().Get(requestIDHeader)
	if responseID == "" || responseID == "injected" {
		t.Fatalf("X-Request-Id = %q, want a fresh value", responseID)
	}
	if problem := decodeProblem(t, recorder.Body); problem.RequestID != responseID {
		t.Fatalf("body request_id = %q, header = %q", problem.RequestID, responseID)
	}
}
