package accounts

import (
	"context"
	"database/sql"
	"net/http"
	"testing"
)

const (
	adminEmail            = "root@example.com"
	adminPassword         = "root horse battery"
	replacementAdminEmail = "boss@example.com"
	replacementPassword   = "boss horse battery"
	promotedAdminPassword = "promoted horse battery"
	adminRole             = "admin"
	memberRole            = "member"
)

func roleOf(t testing.TB, baseURL, token string) string {
	t.Helper()
	got := getMe(t, baseURL, bearer(token))
	if got.status != http.StatusOK {
		t.Fatalf("me status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}
	return decodeMe(t, got).Role
}

func storedAdminCount(t testing.TB, databasePath string) int {
	t.Helper()
	database, err := sql.Open("sqlite", databasePath)
	if err != nil {
		t.Fatalf("open database %s: %v", databasePath, err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	}()
	var count int
	query := "SELECT COUNT(*) FROM users WHERE role = ?"
	if err := database.QueryRowContext(context.Background(), query, adminRole).Scan(&count); err != nil {
		t.Fatalf("count admins: %v", err)
	}
	return count
}
