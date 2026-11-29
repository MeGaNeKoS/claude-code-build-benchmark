package bookingrepo

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"roombooking/infrastructure/sqlite"
	"roombooking/services/accounts"
	"roombooking/services/booking"
)

const (
	rollbackRoomName   = "Rollback room"
	rollbackRoomKey    = "rollback room"
	rollbackUserEmail  = "rollback@example.com"
	rollbackFirstHour  = 1767258000
	rollbackSecondHour = 1767261600
	workFailedDetail   = "promotion failed part way"
)

var errWorkFailed = errors.New(workFailedDetail)

type seededBooking struct {
	store     *Store
	database  *sql.DB
	bookingID booking.BookingID
	roomID    booking.RoomID
	userID    accounts.UserID
}

func seedConfirmedBooking(t *testing.T) seededBooking {
	t.Helper()
	ctx := context.Background()
	database, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "booking.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})
	if err := sqlite.Migrate(ctx, database); err != nil {
		t.Fatalf("migrate database: %v", err)
	}
	seeded := seededBooking{store: NewStore(database), database: database}
	seeded.userID = accounts.UserID(insertRow(t, database, `INSERT INTO users (email, password_hash, role, created_at) VALUES (?, 'hash', 'member', 0) RETURNING id`, rollbackUserEmail))
	seeded.roomID = booking.RoomID(insertRow(t, database, `INSERT INTO rooms (name, name_key, capacity, created_at) VALUES (?, ?, 2, 0) RETURNING id`, rollbackRoomName, rollbackRoomKey))
	if err := seeded.store.Atomically(ctx, func(tx booking.Tx) error {
		placed, insertErr := tx.InsertBooking(ctx, booking.NewBooking{
			RoomID:    seeded.roomID,
			UserID:    seeded.userID,
			Slot:      booking.SlotAt(rollbackFirstHour),
			CreatedAt: time.Unix(0, 0).UTC(),
		})
		seeded.bookingID = placed.ID
		return insertErr
	}); err != nil {
		t.Fatalf("seed booking: %v", err)
	}
	return seeded
}

func insertRow(t *testing.T, database *sql.DB, statement string, args ...any) int64 {
	t.Helper()
	var id int64
	if err := database.QueryRowContext(context.Background(), statement, args...).Scan(&id); err != nil {
		t.Fatalf("insert row %s: %v", statement, err)
	}
	return id
}

func (s seededBooking) cancelAndRebook(ctx context.Context, tx booking.Tx) error {
	if _, err := tx.WriteStatus(ctx, booking.StatusChange{ID: s.bookingID, Status: booking.StatusCancelled, At: time.Unix(0, 0).UTC()}); err != nil {
		return err
	}
	_, err := tx.InsertBooking(ctx, booking.NewBooking{
		RoomID:    s.roomID,
		UserID:    s.userID,
		Slot:      booking.SlotAt(rollbackSecondHour),
		CreatedAt: time.Unix(0, 0).UTC(),
	})
	return err
}

func (s seededBooking) requireUnchanged(t *testing.T) {
	t.Helper()
	var status string
	if err := s.database.QueryRowContext(context.Background(), `SELECT status FROM bookings WHERE id = ?`, int64(s.bookingID)).Scan(&status); err != nil {
		t.Fatalf("read booking status: %v", err)
	}
	if status != string(booking.StatusConfirmed) {
		t.Errorf("booking status = %q, want %q", status, booking.StatusConfirmed)
	}
	var rows int
	if err := s.database.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM bookings`).Scan(&rows); err != nil {
		t.Fatalf("count bookings: %v", err)
	}
	if rows != 1 {
		t.Errorf("booking rows = %d, want 1", rows)
	}
}

func TestAtomicallyUndoesEveryWriteWhenWorkReturnsAnError(t *testing.T) {
	t.Parallel()
	seeded := seedConfirmedBooking(t)

	err := seeded.store.Atomically(context.Background(), func(tx booking.Tx) error {
		if err := seeded.cancelAndRebook(context.Background(), tx); err != nil {
			return err
		}
		return errWorkFailed
	})

	if !errors.Is(err, errWorkFailed) {
		t.Fatalf("error = %v, want %v", err, errWorkFailed)
	}
	seeded.requireUnchanged(t)
}

func TestAtomicallyUndoesEveryWriteWhenWorkPanics(t *testing.T) {
	t.Parallel()
	seeded := seedConfirmedBooking(t)

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		if err := seeded.store.Atomically(context.Background(), func(tx booking.Tx) error {
			if err := seeded.cancelAndRebook(context.Background(), tx); err != nil {
				return err
			}
			panic(workFailedDetail)
		}); err != nil {
			t.Errorf("Atomically returned %v, want a panic", err)
		}
	}()

	if recovered != workFailedDetail {
		t.Fatalf("recovered = %v, want the panic %q to propagate", recovered, workFailedDetail)
	}
	seeded.requireUnchanged(t)
}
