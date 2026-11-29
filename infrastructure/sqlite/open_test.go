package sqlite

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	connectionsHeldAtOnce = 3
	blockedBeginLimit     = 100 * time.Millisecond
	beginWaitLimit        = 10 * time.Second
)

type pragmaCase struct {
	pragma string
	want   string
}

var connectionPragmas = []pragmaCase{
	{pragma: "PRAGMA journal_mode", want: "wal"},
	{pragma: "PRAGMA foreign_keys", want: "1"},
	{pragma: "PRAGMA busy_timeout", want: "5000"},
}

func TestOpenSetsPragmasOnEveryConnection(t *testing.T) {
	db := openTempDatabase(t)
	ctx := context.Background()

	connections := make([]*sql.Conn, 0, connectionsHeldAtOnce)
	for range connectionsHeldAtOnce {
		conn, err := db.Conn(ctx)
		if err != nil {
			t.Fatalf("take connection: %v", err)
		}
		t.Cleanup(func() {
			if err := conn.Close(); err != nil {
				t.Errorf("close connection: %v", err)
			}
		})
		connections = append(connections, conn)
	}

	for index, conn := range connections {
		for _, check := range connectionPragmas {
			var got string
			if err := conn.QueryRowContext(ctx, check.pragma).Scan(&got); err != nil {
				t.Fatalf("connection %d: %s: %v", index, check.pragma, err)
			}
			if got != check.want {
				t.Errorf("connection %d: %s = %q, want %q", index, check.pragma, got, check.want)
			}
		}
	}
}

func TestOpenBeginsTransactionsWithWriteLock(t *testing.T) {
	db := openTempDatabase(t)
	ctx := context.Background()

	first, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin first transaction: %v", err)
	}
	secondBegun := make(chan *sql.Tx, 1)
	secondErr := make(chan error, 1)
	go func() {
		second, err := db.BeginTx(ctx, nil)
		if err != nil {
			secondErr <- err
			return
		}
		secondBegun <- second
	}()

	select {
	case <-secondBegun:
		t.Fatal("second transaction began while the first holds the write lock")
	case err := <-secondErr:
		t.Fatalf("begin second transaction: %v", err)
	case <-time.After(blockedBeginLimit):
	}

	if err := first.Commit(); err != nil {
		t.Fatalf("commit first transaction: %v", err)
	}
	select {
	case second := <-secondBegun:
		if err := second.Rollback(); err != nil {
			t.Errorf("roll back second transaction: %v", err)
		}
	case err := <-secondErr:
		t.Fatalf("begin second transaction after commit: %v", err)
	case <-time.After(beginWaitLimit):
		t.Fatalf("second transaction did not begin within %s after the first committed", beginWaitLimit)
	}
}

func TestOpenFailsNamingPathWhenDirectoryMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "roombooking.db")

	db, err := Open(context.Background(), path)

	if err == nil {
		if closeErr := db.Close(); closeErr != nil {
			t.Errorf("close database: %v", closeErr)
		}
		t.Fatalf("Open(%s) succeeded, want an error", path)
	}
	if !strings.Contains(err.Error(), path) {
		t.Errorf("error %q does not name path %s", err, path)
	}
}

func openTempDatabase(t *testing.T) *sql.DB {
	t.Helper()
	db, err := Open(context.Background(), filepath.Join(t.TempDir(), "roombooking.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})
	return db
}
