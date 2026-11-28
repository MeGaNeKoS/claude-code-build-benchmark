package booking

import (
	"context"
	"errors"
	"testing"

	"roombooking/services/booking"
)

func TestRescheduleBookingHandsDecideTheTargetViewAndWritesTheMove(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a", "account-b")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 2)
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-1", "room-1", "account-a", slotAt(10)))
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-2", "room-2", "account-b", slotAt(10)))
	var seen booking.MoveView
	move := booking.BookingMove{
		ID:     "booking-1",
		RoomID: "room-2",
		Start:  slotAt(10),
		Decide: func(view booking.MoveView) (booking.MoveOutcome, error) {
			seen = view
			moved := view.Current
			moved.RoomID = "room-2"
			return booking.MoveOutcome{Booking: moved}, nil
		},
	}

	returned, err := fixture.store.RescheduleBooking(context.Background(), move)
	if err != nil {
		t.Fatalf("RescheduleBooking: %v", err)
	}
	if seen.Target == nil {
		t.Fatal("Decide saw a nil target for a live room")
	}
	if seen.Target.Room.ID != "room-2" || seen.Target.Confirmed != 1 || seen.Target.HolderHasHour {
		t.Fatalf("target view = %+v, want room-2 with one confirmed and no holder (this booking ignored)", seen.Target)
	}
	listings := readListingsOf(t, fixture.store, "account-a")
	if len(listings) != 1 {
		t.Fatalf("account-a listings = %d, want 1", len(listings))
	}
	read := listings[0]
	if read.Booking.RoomID != "room-2" || read.RoomName != "Lab" || !read.Booking.Start.Equal(slotAt(10)) {
		t.Fatalf("stored listing = %+v, want the booking in Lab at 10:00", read)
	}
	if !sameStoredBooking(read.Booking, returned) {
		t.Fatalf("stored booking %+v does not match returned %+v", read.Booking, returned)
	}
}

func TestRescheduleBookingTargetIsNilForMissingOrDeletedRoom(t *testing.T) {
	rooms := []struct {
		label  string
		roomID booking.RoomID
		setup  func(t *testing.T, fixture testStore)
	}{
		{
			label:  "missing room",
			roomID: "room-9",
			setup:  func(t *testing.T, fixture testStore) {},
		},
		{
			label:  "deleted room",
			roomID: "room-3",
			setup: func(t *testing.T, fixture testStore) {
				mustCreateRoom(t, fixture.store, "room-3", "Annex", 2)
				mustSoftDeleteRoom(t, fixture.db, "room-3")
			},
		},
	}
	for _, row := range rooms {
		t.Run(row.label, func(t *testing.T) {
			fixture := openTestStore(t)
			seedAccounts(t, fixture.db, "account-a")
			mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
			row.setup(t, fixture)
			mustInsertBooking(t, fixture.db, confirmedRowFor("booking-1", "room-1", "account-a", slotAt(10)))
			var seen *booking.SlotView
			move := booking.BookingMove{
				ID:     "booking-1",
				RoomID: row.roomID,
				Start:  slotAt(10),
				Decide: func(view booking.MoveView) (booking.MoveOutcome, error) {
					seen = view.Target
					return booking.MoveOutcome{}, errRefusedByRule
				},
			}

			if _, err := fixture.store.RescheduleBooking(context.Background(), move); !errors.Is(err, errRefusedByRule) {
				t.Fatalf("RescheduleBooking error = %v, want the Decide error unchanged", err)
			}
			if seen != nil {
				t.Fatalf("target = %+v, want nil for a %s", seen, row.label)
			}
		})
	}
}
