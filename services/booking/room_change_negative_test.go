package booking

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"
)

func TestReplaceRoomRefusesMissingRoom(t *testing.T) {
	store := &fakeStore{}
	_, err := newTestService(store).ReplaceRoom(context.Background(), "room-9", roomInput("Lab", 2, validHours))
	if !errors.Is(err, ErrRoomNotFound) {
		t.Fatalf("ReplaceRoom error = %v, want ErrRoomNotFound", err)
	}
}

func TestDeleteRoomRefusesMissingRoom(t *testing.T) {
	store := &fakeStore{}
	err := newTestService(store).DeleteRoom(context.Background(), "room-9")
	if !errors.Is(err, ErrRoomNotFound) {
		t.Fatalf("DeleteRoom error = %v, want ErrRoomNotFound", err)
	}
}

func TestReplaceRoomRefusesNameTakenByAnotherRoom(t *testing.T) {
	store := &fakeStore{rooms: []Room{labRoom(2, validHours), {ID: "room-2", Name: "Hall", Capacity: 4, Hours: validHours, CreatedAt: testStart}}}
	_, err := newTestService(store).ReplaceRoom(context.Background(), "room-1", roomInput("hall", 2, validHours))
	if !errors.Is(err, ErrRoomNameTaken) {
		t.Fatalf("ReplaceRoom error = %v, want ErrRoomNameTaken", err)
	}
}

func TestReplaceRoomRefusesInvalidInputBeforeTheStore(t *testing.T) {
	store := &fakeStore{rooms: []Room{labRoom(2, validHours)}}
	_, err := newTestService(store).ReplaceRoom(context.Background(), "room-1", roomInput("Lab", 0, validHours))
	var validation *ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("ReplaceRoom error = %v, want *ValidationError", err)
	}
	if len(store.replaces) != 0 {
		t.Fatalf("store received %d replace calls, want none", len(store.replaces))
	}
}

func TestReplaceRoomRefusesEditStrandingMoreThanTwentySlots(t *testing.T) {
	original := labRoom(2, openEveryDay)
	bookings := make([]Booking, 0, 50)
	for hour := range 25 {
		start := mustParseInstant(t, "2026-11-30T00:00:00Z").Add(time.Duration(hour) * time.Hour)
		bookings = append(bookings,
			bookingAt(fmt.Sprintf("booking-a-%02d", hour), "room-1", start),
			bookingAt(fmt.Sprintf("booking-b-%02d", hour), "room-1", start))
	}
	store := &fakeStore{rooms: []Room{original}, bookings: bookings}

	_, err := newTestService(store).ReplaceRoom(context.Background(), "room-1", roomInput("Lab", 1, openEveryDay))
	var stranded *EditStrandsBookingsError
	if !errors.As(err, &stranded) {
		t.Fatalf("ReplaceRoom error = %v, want *EditStrandsBookingsError", err)
	}
	if stranded.Total != 25 || len(stranded.Slots) != MaxListedStrandedSlots {
		t.Fatalf("Total = %d, listed = %d, want 25 and %d", stranded.Total, len(stranded.Slots), MaxListedStrandedSlots)
	}
	for index, slot := range stranded.Slots {
		if !slot.Equal(mustParseInstant(t, "2026-11-30T00:00:00Z").Add(time.Duration(index) * time.Hour)) {
			t.Fatalf("listed slot %d = %v, want the slots in order", index, slot)
		}
	}
	if !reflect.DeepEqual(store.rooms[0], original) {
		t.Fatalf("stored room = %+v, want it unchanged", store.rooms[0])
	}
}

func TestReplaceRoomCountsStartedSlotsWhenStartsAfterIsZero(t *testing.T) {
	store := &fakeStore{
		rooms: []Room{labRoom(2, openEveryDay)},
		bookings: []Booking{
			bookingAt("booking-1", "room-1", mustParseInstant(t, "2026-11-29T11:00:00Z")),
			bookingAt("booking-2", "room-1", mustParseInstant(t, "2026-11-29T11:00:00Z")),
		},
	}
	checked := mustCheckRoom(t, roomInput("Lab", 1, openEveryDay))
	decide := func(view RoomEditView) (RoomReplaceOutcome, error) {
		return replacedRoom(view, checked, time.UTC, promotionClock{})
	}
	_, err := store.ReplaceRoom(context.Background(), RoomReplace{ID: "room-1", Decide: decide})
	var stranded *EditStrandsBookingsError
	if !errors.As(err, &stranded) {
		t.Fatalf("ReplaceRoom error = %v, want *EditStrandsBookingsError for the started slot", err)
	}
}

func TestDeleteRoomRefusesRoomWithFutureBooking(t *testing.T) {
	store := &fakeStore{
		rooms:    []Room{labRoom(2, validHours)},
		bookings: []Booking{bookingAt("booking-1", "room-1", mustParseInstant(t, "2026-11-30T10:00:00Z"))},
	}
	service := newTestService(store)
	if err := service.DeleteRoom(context.Background(), "room-1"); !errors.Is(err, ErrRoomHasFutureBookings) {
		t.Fatalf("DeleteRoom error = %v, want ErrRoomHasFutureBookings", err)
	}
	if _, err := service.Room(context.Background(), "room-1"); err != nil {
		t.Fatalf("Room after refused delete: %v, want the room still live", err)
	}
}
