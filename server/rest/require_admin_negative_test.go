package rest

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequireAdminWithoutCallerAnswers500(t *testing.T) {
	handler := requireAdmin(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler ran without a caller on the context")
	}))
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, roomsPath, nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", recorder.Code)
	}
	if problem := decodeProblem(t, recorder.Body); problem.Code != "internal_error" {
		t.Fatalf("code = %q, want internal_error", problem.Code)
	}
}
