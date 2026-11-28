package sqlite

import (
	"context"
	"database/sql"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/pressly/goose/v3"
)

const (
	testWaitWindow      = 200 * time.Millisecond
	testWriteLockWindow = 5 * time.Second
	testConnectionCount = 3
)

func closeOnCleanup(t *testing.T, db *sql.DB) {
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})
}

func queryString(t *testing.T, db *sql.DB, query string) string {
	t.Helper()
	var value string
	if err := db.QueryRow(query).Scan(&value); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return value
}

func queryInt(t *testing.T, conn *sql.Conn, query string) int {
	t.Helper()
	var value int
	if err := conn.QueryRowContext(context.Background(), query).Scan(&value); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return value
}

func TestOpenCreatesWALDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rooms.db")
	db, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("Open error = %v, want nil", err)
	}
	closeOnCleanup(t, db)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("database file: %v", err)
	}
	if mode := queryString(t, db, "PRAGMA journal_mode"); mode != "wal" {
		t.Errorf("journal_mode = %q, want %q", mode, "wal")
	}
}

func TestOpenAppliesSettingsOnEveryConnection(t *testing.T) {
	db, err := Open(context.Background(), filepath.Join(t.TempDir(), "rooms.db"))
	if err != nil {
		t.Fatalf("Open error = %v, want nil", err)
	}
	closeOnCleanup(t, db)
	conns := make([]*sql.Conn, 0, testConnectionCount)
	for range testConnectionCount {
		conn, err := db.Conn(context.Background())
		if err != nil {
			t.Fatalf("db.Conn: %v", err)
		}
		conns = append(conns, conn)
	}
	defer func() {
		for _, conn := range conns {
			if err := conn.Close(); err != nil {
				t.Errorf("close connection: %v", err)
			}
		}
	}()
	for index, conn := range conns {
		if got := queryInt(t, conn, "PRAGMA foreign_keys"); got != 1 {
			t.Errorf("connection %d foreign_keys = %d, want 1", index, got)
		}
		if got := queryInt(t, conn, "PRAGMA busy_timeout"); got != busyTimeoutMillis {
			t.Errorf("connection %d busy_timeout = %d, want %d", index, got, busyTimeoutMillis)
		}
	}
}

type beginResult struct {
	tx  *sql.Tx
	err error
}

func TestBeginTxTakesWriteLockAtBegin(t *testing.T) {
	db, err := Open(context.Background(), filepath.Join(t.TempDir(), "rooms.db"))
	if err != nil {
		t.Fatalf("Open error = %v, want nil", err)
	}
	closeOnCleanup(t, db)
	if _, err := db.Exec("CREATE TABLE probe (id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatalf("create table: %v", err)
	}

	first, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatalf("first BeginTx: %v", err)
	}
	defer func() {
		_ = first.Rollback()
	}()
	if _, err := first.Exec("INSERT INTO probe (id) VALUES (1)"); err != nil {
		t.Fatalf("insert: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), testWriteLockWindow)
	defer cancel()
	begun := make(chan beginResult, 1)
	go func() {
		tx, err := db.BeginTx(ctx, nil)
		begun <- beginResult{tx: tx, err: err}
	}()

	select {
	case result := <-begun:
		t.Fatalf("second BeginTx returned while first transaction was open: %v", result.err)
	case <-time.After(testWaitWindow):
	}

	if err := first.Commit(); err != nil {
		t.Fatalf("first Commit: %v", err)
	}

	var result beginResult
	select {
	case result = <-begun:
	case <-time.After(testWriteLockWindow):
		t.Fatalf("second BeginTx did not return within %v after the first commit", testWriteLockWindow)
	}
	if result.err != nil {
		t.Fatalf("second BeginTx: %v", result.err)
	}
	defer func() {
		_ = result.tx.Rollback()
	}()
	var rows int
	if err := result.tx.QueryRow("SELECT count(*) FROM probe").Scan(&rows); err != nil {
		t.Fatalf("count: %v", err)
	}
	if rows != 1 {
		t.Errorf("second transaction sees %d rows, want 1", rows)
	}
	if err := result.tx.Commit(); err != nil {
		t.Errorf("second Commit: %v", err)
	}
}

func TestOpenMigratedTwiceAppliesNothingTheSecondTime(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rooms.db")
	migrationFiles := fstest.MapFS{
		"00001_a.sql": &fstest.MapFile{Data: []byte(firstMigrationSQL)},
	}
	first, err := openMigrated(context.Background(), path, migrationFiles)
	if err != nil {
		t.Fatalf("first openMigrated error = %v, want nil", err)
	}
	firstVersion := gooseVersion(t, first, migrationFiles)
	if err := first.Close(); err != nil {
		t.Fatalf("close first: %v", err)
	}
	second, err := openMigrated(context.Background(), path, migrationFiles)
	if err != nil {
		t.Fatalf("second openMigrated error = %v, want nil", err)
	}
	closeOnCleanup(t, second)
	if firstVersion != 1 {
		t.Errorf("first open goose version = %d, want 1", firstVersion)
	}
	if secondVersion := gooseVersion(t, second, migrationFiles); secondVersion != firstVersion {
		t.Errorf("second open goose version = %d, want %d", secondVersion, firstVersion)
	}
}

func gooseVersion(t *testing.T, db *sql.DB, migrationFiles fs.FS) int64 {
	t.Helper()
	provider, err := goose.NewProvider(goose.DialectSQLite3, db, migrationFiles)
	if err != nil {
		t.Fatalf("goose provider: %v", err)
	}
	version, err := provider.GetDBVersion(context.Background())
	if err != nil {
		t.Fatalf("goose version: %v", err)
	}
	return version
}

func TestOpenAcceptsPathsWithSpaceAndHash(t *testing.T) {
	rows := []string{"a b", "c#d"}
	for _, directory := range rows {
		t.Run(directory, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, directory)
			if err := os.Mkdir(dir, 0o755); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
			path := filepath.Join(dir, "rooms.db")
			db, err := Open(context.Background(), path)
			if err != nil {
				t.Fatalf("Open error = %v, want nil", err)
			}
			closeOnCleanup(t, db)
			if _, err := os.Stat(path); err != nil {
				t.Fatalf("database file at %q: %v", path, err)
			}
			assertFilesUnder(t, root, path)
		})
	}
}

func assertFilesUnder(t *testing.T, root string, databasePath string) {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			t.Errorf("unexpected file %q in %q", entry.Name(), root)
		}
	}
	err = filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		if path != databasePath && path != databasePath+"-wal" && path != databasePath+"-shm" {
			t.Errorf("unexpected file %q, database is %q", path, databasePath)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
}
