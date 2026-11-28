package booking

import (
	"context"
	"testing"
	"time"

	"roombooking/services/booking"
)

func TestCreatedRoomReadsBackWithEveryField(t *testing.T) {
	testStore := openTestStore(t)
	room := testRoom("room-1", "Meeting")
	room.Hours = booking.OpeningHours{
		time.Monday:   {Open: 8, Close: 18},
		time.Saturday: {Open: 0, Close: 24},
	}
	if err := testStore.store.CreateRoom(context.Background(), room); err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}

	got, err := testStore.store.RoomByID(context.Background(), room.ID)
	if err != nil {
		t.Fatalf("RoomByID: %v", err)
	}
	if got.ID != room.ID || got.Name != room.Name || got.Capacity != room.Capacity {
		t.Fatalf("RoomByID fields = %+v, want %+v", got, room)
	}
	if !got.CreatedAt.Equal(room.CreatedAt) {
		t.Fatalf("CreatedAt = %v, want %v", got.CreatedAt, room.CreatedAt)
	}
	for day := time.Sunday; day <= time.Saturday; day++ {
		want, wantOpen := room.Hours[day]
		have, haveOpen := got.Hours[day]
		if haveOpen != wantOpen || have != want {
			t.Fatalf("hours on %v = %+v (present %t), want %+v (present %t)", day, have, haveOpen, want, wantOpen)
		}
	}
}

func TestRoomsListsLiveRoomsByNameKeyThenID(t *testing.T) {
	testStore := openTestStore(t)
	ctx := context.Background()
	for _, room := range []booking.Room{
		testRoom("room-a", "Zebra"),
		testRoom("room-b", "apple"),
		testRoom("room-c", "Mango"),
		testRoom("room-d", "Gone"),
	} {
		if err := testStore.store.CreateRoom(ctx, room); err != nil {
			t.Fatalf("CreateRoom %s: %v", room.ID, err)
		}
	}
	if _, err := testStore.db.ExecContext(ctx, `UPDATE rooms SET deleted_at = 1 WHERE id = ?`, "room-d"); err != nil {
		t.Fatalf("mark room deleted: %v", err)
	}

	rooms, err := testStore.store.Rooms(ctx)
	if err != nil {
		t.Fatalf("Rooms: %v", err)
	}
	wantIDs := []booking.RoomID{"room-b", "room-c", "room-a"}
	if len(rooms) != len(wantIDs) {
		t.Fatalf("Rooms returned %d rooms, want %d", len(rooms), len(wantIDs))
	}
	for index, want := range wantIDs {
		if rooms[index].ID != want {
			t.Fatalf("Rooms[%d] = %s, want %s", index, rooms[index].ID, want)
		}
	}
}
