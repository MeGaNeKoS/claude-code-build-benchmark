package booking

import "testing"

func TestRoomNameKeyDiffersForDifferentNames(t *testing.T) {
	if RoomNameKey("Room 1") == RoomNameKey("Room 2") {
		t.Fatalf("RoomNameKey(%q) = RoomNameKey(%q) = %q, want different", "Room 1", "Room 2", RoomNameKey("Room 1"))
	}
}
