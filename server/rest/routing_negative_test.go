package rest

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUnroutableRequestsAnswerProblems(t *testing.T) {
	rows := []struct {
		name       string
		method     string
		target     string
		wantStatus int
		wantCode   string
		wantAllow  string
	}{
		{name: "unknown path", method: http.MethodGet, target: "/nope", wantStatus: http.StatusNotFound, wantCode: "not_found"},
		{name: "wrong method", method: http.MethodPost, target: "/healthz", wantStatus: http.StatusMethodNotAllowed, wantCode: "method_not_allowed", wantAllow: "GET, HEAD"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			handler, _ := newTestHandler(NewReadiness(passingCheck))

			recorder := serve(handler, httptest.NewRequest(row.method, row.target, nil))

			if recorder.Code != row.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, row.wantStatus)
			}
			if contentType := recorder.Header().Get("Content-Type"); contentType != problemContentType {
				t.Fatalf("Content-Type = %q, want %q", contentType, problemContentType)
			}
			if problem := decodeProblem(t, recorder.Body); problem.Code != row.wantCode {
				t.Fatalf("code = %q, want %q", problem.Code, row.wantCode)
			}
			if allow := recorder.Header().Get("Allow"); allow != row.wantAllow {
				t.Fatalf("Allow = %q, want %q", allow, row.wantAllow)
			}
		})
	}
}
