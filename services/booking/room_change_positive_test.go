package booking

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestReplaceRoomStoresTheNewFieldsAndKeepsIdentity(t *testing.T) {
	store := &fakeStore{
		rooms:    []Room{labRoom(2, validHours)},
		bookings: []Booking{bookingAt("booking-1", "room-1", mustParseInstant(t, "2026-11-30T10:00:00Z"))},
	}
	room, err := newTestService(store).ReplaceRoom(context.Background(), "room-1", roomInput("Hall", 1, validHours))
	if err != nil {
		t.Fatalf("ReplaceRoom: %v", err)
	}
	want := Room{ID: "room-1", Name: "Hall", Capacity: 1, Hours: validHours, CreatedAt: testStart}
	if !reflect.DeepEqual(room, want) {
		t.Fatalf("returned room = %+v, want %+v", room, want)
	}
	if len(store.rooms) != 1 || !reflect.DeepEqual(store.rooms[0], want) {
		t.Fatalf("stored rooms = %+v, want one room %+v", store.rooms, want)
	}
}

func TestReplaceRoomAcceptsItsOwnNameInAnotherCase(t *testing.T) {
	store := &fakeStore{rooms: []Room{labRoom(2, validHours)}}
	room, err := newTestService(store).ReplaceRoom(context.Background(), "room-1", roomInput("LAB", 2, validHours))
	if err != nil {
		t.Fatalf("ReplaceRoom: %v", err)
	}
	if room.Name != "LAB" {
		t.Fatalf("name = %q, want LAB", room.Name)
	}
}

func TestReplaceRoomIgnoresSlotsThatHaveStarted(t *testing.T) {
	store := &fakeStore{
		rooms: []Room{labRoom(2, openEveryDay)},
		bookings: []Booking{
			bookingAt("booking-1", "room-1", mustParseInstant(t, "2026-11-29T11:00:00Z")),
			bookingAt("booking-2", "room-1", mustParseInstant(t, "2026-11-29T11:00:00Z")),
			bookingAt("booking-3", "room-1", testStart),
			bookingAt("booking-4", "room-1", testStart),
		},
	}
	if _, err := newTestService(store).ReplaceRoom(context.Background(), "room-1", roomInput("Lab", 1, openEveryDay)); err != nil {
		t.Fatalf("ReplaceRoom: %v", err)
	}
	if len(store.replaces) != 1 || !store.replaces[0].StartsAfter.Equal(testStart) {
		t.Fatalf("replace StartsAfter = %v, want the clock %v", store.replaces, testStart)
	}
}

func TestDeleteRoomMarksRoomDeletedWhenBookingsAreOnlyPast(t *testing.T) {
	store := &fakeStore{
		rooms:    []Room{labRoom(2, validHours)},
		bookings: []Booking{bookingAt("booking-1", "room-1", mustParseInstant(t, "2026-11-29T11:00:00Z"))},
	}
	service := newTestService(store)
	if err := service.DeleteRoom(context.Background(), "room-1"); err != nil {
		t.Fatalf("DeleteRoom: %v", err)
	}
	if _, err := service.Room(context.Background(), "room-1"); !errors.Is(err, ErrRoomNotFound) {
		t.Fatalf("Room after delete = %v, want ErrRoomNotFound", err)
	}
	if len(store.deletes) != 1 || !store.deletes[0].DeletedAt.Equal(testStart) {
		t.Fatalf("delete calls = %+v, want one at the clock %v", store.deletes, testStart)
	}
}
