package accounts

import (
	"context"
	"path/filepath"
	"testing"

	"roombooking/infrastructure/sqlite"
)

func TestEnsureAdminReturnsErrorWhenDatabaseIsClosed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "accounts.db")
	db, err := sqlite.Open(context.Background(), path)
	if err != nil {
		t.Fatalf("sqlite.Open: %v", err)
	}
	store := New(db)
	if err := db.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}
	if err := store.EnsureAdmin(context.Background(), testAdmin("adm1", "admin@example.com", "hash-one")); err == nil {
		t.Fatal("EnsureAdmin on a closed database returned nil")
	}
}
