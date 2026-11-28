package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

const (
	testHeldWriteWindow = 15 * time.Second
)

func insertAccount(t *testing.T, db *sql.DB, id, email string) error {
	t.Helper()
	_, err := db.ExecContext(context.Background(),
		`INSERT INTO accounts (id, email, role, password_hash, created_at) VALUES (?, ?, 'member', 'hash', 0)`,
		id, email)
	return err
}

func TestDriverChecksRecognizeUniqueViolations(t *testing.T) {
	db := openTestDatabase(t)
	if err := insertAccount(t, db, "first", "ann@example.com"); err != nil {
		t.Fatalf("seed account: %v", err)
	}
	duplicateEmail := insertAccount(t, db, "second", "ann@example.com")
	duplicateID := insertAccount(t, db, "first", "bob@example.com")
	rows := []struct {
		name string
		err  error
	}{
		{name: "duplicate unique email", err: duplicateEmail},
		{name: "duplicate primary key", err: duplicateID},
		{name: "duplicate wrapped with %w", err: fmt.Errorf("insert account: %w", duplicateEmail)},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			if row.err == nil {
				t.Fatal("insert succeeded, want a unique violation")
			}
			if !IsUniqueViolation(row.err) {
				t.Errorf("IsUniqueViolation(%v) = false, want true", row.err)
			}
			if IsBusy(row.err) {
				t.Errorf("IsBusy(%v) = true, want false", row.err)
			}
		})
	}
}

func TestDriverChecksRecognizeHeldWriteAsBusy(t *testing.T) {
	path := filepath.Join(t.TempDir(), "held.db")
	db, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	closeOnCleanup(t, db)
	holder, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("Open holder: %v", err)
	}
	closeOnCleanup(t, holder)
	held, err := holder.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatalf("BeginTx holder: %v", err)
	}
	t.Cleanup(func() {
		if err := held.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
			t.Errorf("rollback holder: %v", err)
		}
	})

	ctx, cancel := context.WithTimeout(context.Background(), testHeldWriteWindow)
	defer cancel()
	started := time.Now()
	_, err = db.ExecContext(ctx,
		`INSERT INTO accounts (id, email, role, password_hash, created_at) VALUES ('x', 'x@example.com', 'member', 'hash', 0)`)

	if !IsBusy(err) {
		t.Fatalf("IsBusy(%v) = false, want true", err)
	}
	if IsUniqueViolation(err) {
		t.Errorf("IsUniqueViolation(%v) = true, want false", err)
	}
	if elapsed := time.Since(started); elapsed >= testHeldWriteWindow {
		t.Errorf("write waited %v, want under %v", elapsed, testHeldWriteWindow)
	}
}
