package sqlite

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"testing/fstest"
)

const (
	firstMigrationSQL = `-- +goose Up
CREATE TABLE a (id INTEGER PRIMARY KEY);
-- +goose Down
DROP TABLE a;
`
	failingMigrationSQL = `-- +goose Up
CREATE TABLE b (id INTEGER PRIMARY KEY);
THIS IS NOT SQL;
-- +goose Down
DROP TABLE b;
`
)

func tableExists(t *testing.T, db *sql.DB, name string) bool {
	t.Helper()
	var count int
	const query = "SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?"
	if err := db.QueryRow(query, name).Scan(&count); err != nil {
		t.Fatalf("look up table %s: %v", name, err)
	}
	return count == 1
}

func TestOpenMigratedFailureRollsBackAndCloses(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rooms.db")
	migrationFiles := fstest.MapFS{
		"00001_a.sql": &fstest.MapFile{Data: []byte(firstMigrationSQL)},
		"00002_b.sql": &fstest.MapFile{Data: []byte(failingMigrationSQL)},
	}

	db, err := openMigrated(context.Background(), path, migrationFiles)
	if err == nil {
		t.Fatalf("openMigrated error = nil, want an error for the failing migration")
	}
	if db != nil {
		t.Fatalf("openMigrated returned a database alongside the error")
	}

	direct, err := sql.Open(driverName, dataSourceName(path))
	if err != nil {
		t.Fatalf("open file directly: %v", err)
	}
	closeOnCleanup(t, direct)
	if !tableExists(t, direct, "a") {
		t.Errorf("table a is missing, the first migration should have been kept")
	}
	if tableExists(t, direct, "b") {
		t.Errorf("table b exists, the failing migration should have been rolled back")
	}
}

func TestOpenRefusesDirectoryPath(t *testing.T) {
	db, err := Open(context.Background(), t.TempDir())
	if err == nil {
		closeOnCleanup(t, db)
		t.Fatalf("Open on a directory error = nil, want an error")
	}
	if db != nil {
		t.Fatalf("Open on a directory returned a database alongside the error")
	}
}
