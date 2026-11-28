package rest

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

const testRequestID = "req-1"

func TestWriteProblemCarriesFieldErrors(t *testing.T) {
	recorder := httptest.NewRecorder()
	fieldErrors := []FieldError{{Field: "name", Code: "required", Detail: "name is required"}}

	WriteProblem(recorder, testRequestID, newAppError(testRequestInvalid, "request body is invalid", fieldErrors...))

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
	if contentType := recorder.Header().Get("Content-Type"); contentType != problemContentType {
		t.Fatalf("Content-Type = %q, want %q", contentType, problemContentType)
	}
	problem := decodeProblem(t, recorder.Body)
	if problem.Type != "urn:roombooking:problem:request-invalid" {
		t.Fatalf("type = %q", problem.Type)
	}
	if problem.Title != "Invalid request" || problem.Status != http.StatusBadRequest {
		t.Fatalf("title = %q, status = %d", problem.Title, problem.Status)
	}
	if problem.Detail != "request body is invalid" {
		t.Fatalf("detail = %q", problem.Detail)
	}
	if problem.Instance != "/problems/"+testRequestID {
		t.Fatalf("instance = %q", problem.Instance)
	}
	if problem.Code != "request_invalid" || problem.RequestID != testRequestID {
		t.Fatalf("code = %q, request_id = %q", problem.Code, problem.RequestID)
	}
	if !reflect.DeepEqual(problem.Errors, fieldErrors) {
		t.Fatalf("errors = %+v, want %+v", problem.Errors, fieldErrors)
	}
}

func TestWriteProblemWritesEmptyErrorsArray(t *testing.T) {
	recorder := httptest.NewRecorder()

	WriteProblem(recorder, testRequestID, newAppError(testRequestInvalid, "request body is invalid"))

	if body := recorder.Body.String(); !strings.Contains(body, `"errors":[]`) {
		t.Fatalf("body %s has no empty errors array", body)
	}
}

func TestWriteProblemSetsBearerChallengeOn401(t *testing.T) {
	recorder := httptest.NewRecorder()

	WriteProblem(recorder, testRequestID, newAppError(testAuthorizationRequired, "sign in to continue"))

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
	if challenge := recorder.Header().Get("WWW-Authenticate"); challenge != "Bearer" {
		t.Fatalf("WWW-Authenticate = %q, want Bearer", challenge)
	}
	if problem := decodeProblem(t, recorder.Body); problem.Status != http.StatusUnauthorized {
		t.Fatalf("body status = %d, want %d", problem.Status, http.StatusUnauthorized)
	}
}
