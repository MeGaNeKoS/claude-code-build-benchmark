package rest

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteProblemChallengesUnauthorizedResponses(t *testing.T) {
	unauthorized := problemCode{code: "invalid_credentials", title: "Invalid credentials", status: http.StatusUnauthorized}
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, healthyPath, nil)

	writeProblem(recorder, request, logger, newProblem(unauthorized, "the password does not match"))

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
	if challenge := recorder.Header().Get(challengeHeader); challenge != bearerChallenge {
		t.Errorf("WWW-Authenticate = %q, want %q", challenge, bearerChallenge)
	}
}
