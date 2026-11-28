package booking

import (
	"context"
	"database/sql"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

func nullSeconds(seconds int64) sql.NullInt64 {
	return sql.NullInt64{Int64: seconds, Valid: true}
}

func slotAt(hour int) time.Time {
	return time.Date(2026, 12, 7, hour, 0, 0, 0, time.UTC)
}

func bookingTestNow() time.Time {
	return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
}

func newBookingFor(id string, room booking.RoomID, account accounts.AccountID, start time.Time) booking.Booking {
	return booking.Booking{
		ID:        booking.BookingID(id),
		Account:   account,
		RoomID:    room,
		Start:     start,
		State:     booking.StateConfirmed,
		CreatedAt: bookingTestNow(),
	}
}

func seedSchemaRows(t *testing.T, db *sql.DB) {
	t.Helper()
	seedAccounts(t, db, "account-a", "account-b")
	for _, row := range []roomRow{
		{id: "room-1", name: "Meeting", nameKey: "meeting", capacity: 4},
		{id: "room-2", name: "Lab", nameKey: "lab", capacity: 4},
	} {
		if err := insertRoomRow(db, row); err != nil {
			t.Fatalf("insert room %s: %v", row.id, err)
		}
	}
}

func seedAccounts(t *testing.T, db *sql.DB, ids ...string) {
	t.Helper()
	for _, id := range ids {
		insertAccountRow(t, db, id)
	}
}

func mustCreateRoom(t *testing.T, store *Store, id booking.RoomID, name string, capacity int) {
	t.Helper()
	room := testRoom(id, name)
	room.Capacity = capacity
	if err := store.CreateRoom(context.Background(), room); err != nil {
		t.Fatalf("create room %s: %v", id, err)
	}
}

func mustSoftDeleteRoom(t *testing.T, db *sql.DB, id string) {
	t.Helper()
	if _, err := db.ExecContext(context.Background(), `UPDATE rooms SET deleted_at = 0 WHERE id = ?`, id); err != nil {
		t.Fatalf("soft delete room %s: %v", id, err)
	}
}

func mustInsertBooking(t *testing.T, db *sql.DB, row bookingFixture) {
	t.Helper()
	if err := insertBookingRow(db, row); err != nil {
		t.Fatalf("insert booking %s: %v", row.id, err)
	}
}

func storedBookingCount(t *testing.T, db *sql.DB, query string, args ...any) int {
	t.Helper()
	var count int
	if err := db.QueryRowContext(context.Background(), query, args...).Scan(&count); err != nil {
		t.Fatalf("count bookings: %v", err)
	}
	return count
}

func newBookingService(store *Store, now time.Time) *booking.Service {
	var ids atomic.Int64
	return booking.NewService(booking.Deps{
		Store:    store,
		Now:      func() time.Time { return now },
		NewID:    func() string { return fmt.Sprintf("booking-%d", ids.Add(1)) },
		Location: time.UTC,
	})
}

func callsWithin(t *testing.T, limit time.Duration, calls []func() error) []error {
	t.Helper()
	results := make([]error, len(calls))
	finished := make(chan struct{}, len(calls))
	for i, call := range calls {
		go func() {
			results[i] = call()
			finished <- struct{}{}
		}()
	}
	deadline := time.After(limit)
	for range calls {
		select {
		case <-finished:
		case <-deadline:
			t.Fatalf("calls did not finish within %v", limit)
		}
	}
	return results
}
