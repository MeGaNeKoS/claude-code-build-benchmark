package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBodyLimitStreamedBodies(t *testing.T) {
	rows := []struct {
		name       string
		bodyBytes  int
		wantStatus int
	}{
		{name: "body at the limit reaches the handler", bodyBytes: maxBodyBytes, wantStatus: http.StatusOK},
		{name: "body past the limit answers 413", bodyBytes: maxBodyBytes + 1, wantStatus: http.StatusRequestEntityTooLarge},
	}
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	server := httptest.NewServer(withBodyLimit(logger, readWholeBody(logger)))
	t.Cleanup(server.Close)

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			body := io.MultiReader(bytes.NewReader(make([]byte, row.bodyBytes)))
			request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, server.URL, body)
			if err != nil {
				t.Fatalf("build request: %v", err)
			}
			response, err := http.DefaultClient.Do(request)
			if err != nil {
				t.Fatalf("POST chunked body of %d bytes: %v", row.bodyBytes, err)
			}
			defer func() {
				if err := response.Body.Close(); err != nil {
					t.Errorf("close response body: %v", err)
				}
			}()

			if response.StatusCode != row.wantStatus {
				t.Fatalf("status = %d, want %d", response.StatusCode, row.wantStatus)
			}
			if row.wantStatus != http.StatusRequestEntityTooLarge {
				return
			}
			var problem struct {
				Code string `json:"code"`
			}
			if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
				t.Fatalf("decode problem body: %v", err)
			}
			if problem.Code != payloadTooLarge.code {
				t.Errorf("problem code = %q, want %q", problem.Code, payloadTooLarge.code)
			}
		})
	}
}

func readWholeBody(logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.ReadAll(r.Body); err != nil {
			writeProblem(w, r, logger, err)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
}
