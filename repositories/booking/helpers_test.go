package booking

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"roombooking/infrastructure/sqlite"
	"roombooking/services/booking"
)

type testStore struct {
	store *Store
	db    *sql.DB
	path  string
}

type roomRow struct {
	id        string
	name      string
	nameKey   string
	capacity  int
	deletedAt sql.NullInt64
}

func openTestStore(t *testing.T) testStore {
	t.Helper()
	path := filepath.Join(t.TempDir(), "booking.db")
	db, err := sqlite.Open(context.Background(), path)
	if err != nil {
		t.Fatalf("sqlite.Open: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})
	return testStore{store: New(db), db: db, path: path}
}

func insertRoomRow(db *sql.DB, row roomRow) error {
	_, err := db.ExecContext(context.Background(),
		`INSERT INTO rooms (id, name, name_key, capacity, opening_hours, created_at, deleted_at)
		 VALUES (?, ?, ?, ?, '', ?, ?)`,
		row.id, row.name, row.nameKey, row.capacity, time.Unix(0, 0).Unix(), row.deletedAt)
	return err
}

func testRoom(id booking.RoomID, name string) booking.Room {
	return booking.Room{
		ID:        id,
		Name:      name,
		Capacity:  8,
		Hours:     booking.OpeningHours{time.Monday: {Open: 8, Close: 18}},
		CreatedAt: time.Unix(1_700_000_000, 0).UTC(),
	}
}

func holdWriteLock(t *testing.T, path string) {
	t.Helper()
	holder, err := sqlite.Open(context.Background(), path)
	if err != nil {
		t.Fatalf("sqlite.Open holder: %v", err)
	}
	t.Cleanup(func() {
		if err := holder.Close(); err != nil {
			t.Errorf("close holder: %v", err)
		}
	})
	held, err := holder.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatalf("BeginTx holder: %v", err)
	}
	t.Cleanup(func() {
		if err := held.Rollback(); err != nil && err != sql.ErrTxDone {
			t.Errorf("rollback holder: %v", err)
		}
	})
}
