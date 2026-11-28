package booking

import (
	"context"
	"errors"
	"testing"
	"time"

	"roombooking/services/booking"
)

const concurrentCreateLimit = 10 * time.Second

func TestCreateRoomRejectsLiveNameKeyTaken(t *testing.T) {
	rows := []struct {
		label  string
		first  string
		second string
	}{
		{label: "letter case ASCII", first: "Meeting", second: "MEETING"},
		{label: "letter case Unicode", first: "Ärger", second: "ärger"},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			testStore := openTestStore(t)
			ctx := context.Background()
			if err := testStore.store.CreateRoom(ctx, testRoom("room-1", row.first)); err != nil {
				t.Fatalf("CreateRoom first: %v", err)
			}
			err := testStore.store.CreateRoom(ctx, testRoom("room-2", row.second))
			if !errors.Is(err, booking.ErrRoomNameTaken) {
				t.Fatalf("CreateRoom second error = %v, want ErrRoomNameTaken", err)
			}
		})
	}
}

func TestConcurrentCreatesOfOneNameLetExactlyOneSucceed(t *testing.T) {
	testStore := openTestStore(t)
	ctx, cancel := context.WithTimeout(context.Background(), concurrentCreateLimit)
	defer cancel()
	outcomes := make(chan error, 2)
	for _, id := range []booking.RoomID{"room-1", "room-2"} {
		go func(id booking.RoomID) {
			outcomes <- testStore.store.CreateRoom(ctx, testRoom(id, "Meeting"))
		}(id)
	}

	var succeeded, taken int
	for range 2 {
		select {
		case err := <-outcomes:
			switch {
			case err == nil:
				succeeded++
			case errors.Is(err, booking.ErrRoomNameTaken):
				taken++
			default:
				t.Fatalf("concurrent CreateRoom error = %v", err)
			}
		case <-ctx.Done():
			t.Fatalf("concurrent creates did not finish within %v", concurrentCreateLimit)
		}
	}
	if succeeded != 1 || taken != 1 {
		t.Fatalf("succeeded %d and taken %d, want exactly one of each", succeeded, taken)
	}
}

func TestRoomByIDReportsUnknownAndDeletedRooms(t *testing.T) {
	rows := []struct {
		label string
		id    booking.RoomID
	}{
		{label: "unknown id", id: "room-missing"},
		{label: "soft deleted room", id: "room-deleted"},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			testStore := openTestStore(t)
			ctx := context.Background()
			if err := testStore.store.CreateRoom(ctx, testRoom("room-deleted", "Gone")); err != nil {
				t.Fatalf("CreateRoom: %v", err)
			}
			if _, err := testStore.db.ExecContext(ctx, `UPDATE rooms SET deleted_at = 1 WHERE id = ?`, "room-deleted"); err != nil {
				t.Fatalf("mark room deleted: %v", err)
			}
			_, err := testStore.store.RoomByID(ctx, row.id)
			if !errors.Is(err, booking.ErrRoomNotFound) {
				t.Fatalf("RoomByID(%s) error = %v, want ErrRoomNotFound", row.id, err)
			}
		})
	}
}

func TestCreateRoomReportsBusyDatabase(t *testing.T) {
	testStore := openTestStore(t)
	holdWriteLock(t, testStore.path)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	err := testStore.store.CreateRoom(ctx, testRoom("room-1", "Meeting"))
	if !errors.Is(err, booking.ErrStorageBusy) {
		t.Fatalf("CreateRoom error = %v, want ErrStorageBusy", err)
	}
}
