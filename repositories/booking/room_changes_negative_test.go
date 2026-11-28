package booking

import (
	"context"
	"errors"
	"testing"

	"roombooking/services/booking"
)

func TestReplaceRoomReturnsNotBuiltWithoutDeciding(t *testing.T) {
	store := openTestStore(t).store
	decided := false
	replace := booking.RoomReplace{ID: "room-1", Decide: func(booking.RoomEditView) (booking.Room, error) {
		decided = true
		return booking.Room{}, nil
	}}
	_, err := store.ReplaceRoom(context.Background(), replace)
	if !errors.Is(err, ErrRoomChangesNotBuilt) {
		t.Fatalf("ReplaceRoom error = %v, want ErrRoomChangesNotBuilt", err)
	}
	if decided {
		t.Fatal("ReplaceRoom called Decide")
	}
}

func TestDeleteRoomReturnsNotBuiltWithoutDeciding(t *testing.T) {
	store := openTestStore(t).store
	decided := false
	del := booking.RoomDelete{ID: "room-1", Decide: func(booking.RoomEditView) error {
		decided = true
		return nil
	}}
	err := store.DeleteRoom(context.Background(), del)
	if !errors.Is(err, ErrRoomChangesNotBuilt) {
		t.Fatalf("DeleteRoom error = %v, want ErrRoomChangesNotBuilt", err)
	}
	if decided {
		t.Fatal("DeleteRoom called Decide")
	}
}
