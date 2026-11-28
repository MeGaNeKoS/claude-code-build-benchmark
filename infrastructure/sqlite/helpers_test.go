package sqlite

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

func openTestDatabase(t *testing.T) *sql.DB {
	t.Helper()
	db, err := Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	closeOnCleanup(t, db)
	return db
}
