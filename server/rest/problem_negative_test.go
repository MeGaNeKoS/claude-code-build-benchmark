package rest

import (
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWriteProblemAnswersPlainErrorAsInternalError(t *testing.T) {
	logs := &syncBuffer{}
	previous := slog.Default()
	slog.SetDefault(newJSONLogger(logs))
	t.Cleanup(func() { slog.SetDefault(previous) })
	recorder := httptest.NewRecorder()

	WriteProblem(recorder, testRequestID, errors.New("secret cause"))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
	problem := decodeProblem(t, recorder.Body)
	if problem.Code != "internal_error" {
		t.Fatalf("code = %q, want internal_error", problem.Code)
	}
	if strings.Contains(recorder.Body.String(), "secret cause") {
		t.Fatalf("body leaks the cause: %s", recorder.Body.String())
	}
	if !strings.Contains(logs.String(), "secret cause") {
		t.Fatalf("log lacks the cause: %s", logs.String())
	}
}
