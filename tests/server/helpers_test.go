package server

import (
	"context"
	"io"
	"net/http"
	"path/filepath"
	"testing"
)

const (
	validAdminEmail    = "admin@example.com"
	validAdminPassword = "correct horse battery"
	validTimeZone      = "Europe/Berlin"
	validListenAddress = "127.0.0.1:0"
	validLogLevel      = "info"
)

func environmentFor(t testing.TB) map[string]string {
	t.Helper()
	return map[string]string{
		"ROOMBOOKING_LISTEN_ADDR":    validListenAddress,
		"ROOMBOOKING_DB_PATH":        filepath.Join(t.TempDir(), "roombooking.db"),
		"ROOMBOOKING_TIME_ZONE":      validTimeZone,
		"ROOMBOOKING_ADMIN_EMAIL":    validAdminEmail,
		"ROOMBOOKING_ADMIN_PASSWORD": validAdminPassword,
		"ROOMBOOKING_LOG_LEVEL":      validLogLevel,
	}
}

func environmentList(vars map[string]string) []string {
	list := make([]string, 0, len(vars))
	for name, value := range vars {
		list = append(list, name+"="+value)
	}
	return list
}

type reply struct {
	status      int
	contentType string
	requestID   string
	allow       string
	body        []byte
}

func get(t testing.TB, url string) reply {
	t.Helper()
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("build GET %s: %v", url, err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read body of GET %s: %v", url, err)
	}
	return reply{
		status:      response.StatusCode,
		contentType: response.Header.Get("Content-Type"),
		requestID:   response.Header.Get("X-Request-ID"),
		allow:       response.Header.Get("Allow"),
		body:        body,
	}
}
