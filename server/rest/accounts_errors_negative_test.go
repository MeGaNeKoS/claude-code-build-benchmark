package rest

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestToAppErrorAnswersUnmappedErrorsAsInternal(t *testing.T) {
	recorder := httptest.NewRecorder()

	WriteProblem(recorder, testRequestID, errors.New("disk on fire"))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
	if problem := decodeProblem(t, recorder.Body); problem.Code != "internal_error" || problem.Detail != internalErrorDetail {
		t.Fatalf("problem = %+v, want internal_error with the generic detail", problem)
	}
}

func TestWriteProblemOmitsRetryAfterWhenWaitIsZero(t *testing.T) {
	recorder := httptest.NewRecorder()

	WriteProblem(recorder, testRequestID, &AppError{ProblemCode: SignInLocked, Detail: "locked"})

	if retryAfter, present := recorder.Header()["Retry-After"]; present {
		t.Fatalf("Retry-After = %v, want no header", retryAfter)
	}
}
