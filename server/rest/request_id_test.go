package rest

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

var errRandomSourceBroken = errors.New("random source broken")

type brokenRandom struct{}

func (brokenRandom) Read([]byte) (int, error) {
	return 0, errRandomSourceBroken
}

func TestRequestIDReadFailureAnswersInternalError(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	reached := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
	})
	server := httptest.NewServer(withRequestID(logger, brokenRandom{}, next))
	t.Cleanup(server.Close)

	got := sendGet(t, server.URL+healthyPath)

	if reached {
		t.Errorf("handler ran without a request id")
	}
	if got.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", got.StatusCode, http.StatusInternalServerError)
	}
	var problem struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(got.Body, &problem); err != nil {
		t.Fatalf("decode problem body %s: %v", got.Body, err)
	}
	if problem.Code != internalError.code {
		t.Errorf("problem code = %q, want %q", problem.Code, internalError.code)
	}
}
