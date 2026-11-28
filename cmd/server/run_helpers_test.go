package main

import (
	"io"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"roombooking/infrastructure/config"
)

const (
	startupLimit      = 10 * time.Second
	interruptExitTime = 5 * time.Second
	processLimit      = 25 * time.Second
)

func testEnvironment(dbPath string) map[string]string {
	return map[string]string{
		"ROOMBOOKING_LISTEN_ADDR":    "127.0.0.1:0",
		"ROOMBOOKING_DB_PATH":        dbPath,
		"ROOMBOOKING_TIMEZONE":       "Europe/Berlin",
		"ROOMBOOKING_ADMIN_EMAIL":    "admin@example.com",
		"ROOMBOOKING_ADMIN_PASSWORD": "correct horse battery staple",
	}
}

func testDatabasePath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "room.db")
}

func lookupIn(values map[string]string) config.LookupFunc {
	return func(name string) (string, bool) {
		value, set := values[name]
		return value, set
	}
}

func closeBody(t *testing.T, body io.Closer) {
	t.Helper()
	if err := body.Close(); err != nil {
		t.Errorf("close response body: %v", err)
	}
}

func getStatus(t *testing.T, url string) int {
	t.Helper()
	response, err := http.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer closeBody(t, response.Body)
	return response.StatusCode
}
