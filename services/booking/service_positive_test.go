package booking

import (
	"context"
	"reflect"
	"testing"
)

func TestCreateRoomStoresAndReturnsRoomWithEveryField(t *testing.T) {
	store := &fakeStore{}
	service := newTestService(store)
	room, err := service.CreateRoom(context.Background(), roomInput("  Lab  ", 10, validHours))
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	want := Room{ID: "room-1", Name: "Lab", Capacity: 10, Hours: validHours, CreatedAt: testStart}
	if !reflect.DeepEqual(room, want) {
		t.Fatalf("returned room = %+v, want %+v", room, want)
	}
	if len(store.rooms) != 1 || !reflect.DeepEqual(store.rooms[0], want) {
		t.Fatalf("stored rooms = %+v, want one room %+v", store.rooms, want)
	}
}

func TestRoomsReturnsStoreRoomsInOrder(t *testing.T) {
	first := Room{ID: "room-1", Name: "Lab", Capacity: 10, Hours: validHours, CreatedAt: testStart}
	second := Room{ID: "room-2", Name: "Hall", Capacity: 40, Hours: validHours, CreatedAt: testStart}
	store := &fakeStore{rooms: []Room{first, second}}
	rooms, err := newTestService(store).Rooms(context.Background())
	if err != nil {
		t.Fatalf("Rooms: %v", err)
	}
	if !reflect.DeepEqual(rooms, []Room{first, second}) {
		t.Fatalf("Rooms = %+v, want %+v", rooms, []Room{first, second})
	}
}

func TestRoomReturnsTheRoomWithThatID(t *testing.T) {
	second := Room{ID: "room-2", Name: "Hall", Capacity: 40, Hours: validHours, CreatedAt: testStart}
	store := &fakeStore{rooms: []Room{{ID: "room-1", Name: "Lab"}, second}}
	room, err := newTestService(store).Room(context.Background(), "room-2")
	if err != nil {
		t.Fatalf("Room: %v", err)
	}
	if !reflect.DeepEqual(room, second) {
		t.Fatalf("Room = %+v, want %+v", room, second)
	}
}
