package rest

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestLogNeverRecordsRawPathAndNamesUnknownMethods(t *testing.T) {
	const secretSegment = "secretpath"
	rows := []struct {
		name       string
		method     string
		target     string
		wantMethod string
		wantRoute  string
	}{
		{name: "unmatched long path", method: http.MethodGet, target: "/nope/" + strings.Repeat(secretSegment, 100), wantMethod: http.MethodGet, wantRoute: "unmatched"},
		{name: "unknown method", method: "XYZ", target: "/healthz", wantMethod: "OTHER", wantRoute: "unmatched"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			handler, logs := newTestHandler(NewReadiness(passingCheck))

			serve(handler, httptest.NewRequest(row.method, row.target, nil))

			lines := decodeLogLines(t, logs)
			if len(lines) != 1 {
				t.Fatalf("log lines = %d, want 1", len(lines))
			}
			if lines[0]["method"] != row.wantMethod || lines[0]["route"] != row.wantRoute {
				t.Fatalf("method = %v, route = %v", lines[0]["method"], lines[0]["route"])
			}
			if strings.Contains(logs.String(), secretSegment) {
				t.Fatalf("raw path logged: %s", logs.String())
			}
		})
	}
}
