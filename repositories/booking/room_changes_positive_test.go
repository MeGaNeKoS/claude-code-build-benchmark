package booking

import (
	"context"
	"reflect"
	"testing"
	"time"

	"roombooking/services/booking"
)

func editNow() time.Time {
	return time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
}

func tomorrowAt(hour int) time.Time {
	return time.Date(2026, 12, 2, hour, 0, 0, 0, time.UTC)
}

func TestReplaceRoomPassesFutureConfirmedCountsAndWritesRoom(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a", "account-b", "account-c", "account-d")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 4)
	confirmed := func(id, account string, start time.Time) bookingFixture {
		return bookingFixture{id: id, roomID: "room-1", accountID: account, startSeconds: start.Unix(), state: "confirmed", createdSeconds: bookingTestNow().Unix()}
	}
	mustInsertBooking(t, fixture.db, confirmed("booking-1", "account-a", tomorrowAt(10)))
	mustInsertBooking(t, fixture.db, confirmed("booking-2", "account-b", tomorrowAt(10)))
	mustInsertBooking(t, fixture.db, confirmed("booking-3", "account-c", tomorrowAt(11)))
	mustInsertBooking(t, fixture.db, bookingFixture{id: "booking-4", roomID: "room-1", accountID: "account-d", startSeconds: tomorrowAt(12).Unix(), state: "cancelled", createdSeconds: bookingTestNow().Unix(), cancelledSeconds: nullSeconds(editNow().Unix())})
	mustInsertBooking(t, fixture.db, confirmed("booking-5", "account-a", tomorrowAt(8)))
	mustInsertBooking(t, fixture.db, confirmed("booking-6", "account-b", tomorrowAt(8)))

	changed := booking.Room{ID: "room-1", Name: "Boardroom", Capacity: 3, Hours: booking.OpeningHours{time.Tuesday: {Open: 9, Close: 17}}}
	var view booking.RoomEditView
	replaced, err := fixture.store.ReplaceRoom(context.Background(), booking.RoomReplace{
		ID:          "room-1",
		StartsAfter: editNow(),
		Decide: func(seen booking.RoomEditView) (booking.RoomReplaceOutcome, error) {
			view = seen
			return booking.RoomReplaceOutcome{Room: changed}, nil
		},
	})
	if err != nil {
		t.Fatalf("ReplaceRoom: %v", err)
	}

	wantSlots := []booking.SlotCount{{Start: tomorrowAt(10), Confirmed: 2}, {Start: tomorrowAt(11), Confirmed: 1}}
	if !reflect.DeepEqual(view.FutureSlots, wantSlots) {
		t.Fatalf("view slots = %v, want %v", view.FutureSlots, wantSlots)
	}
	if view.Room.ID != "room-1" || view.Room.Name != "Meeting" {
		t.Fatalf("view room = %+v, want the room before the edit", view.Room)
	}
	stored, err := fixture.store.RoomByID(context.Background(), "room-1")
	if err != nil {
		t.Fatalf("RoomByID: %v", err)
	}
	want := booking.Room{
		ID:        "room-1",
		Name:      "Boardroom",
		Capacity:  3,
		Hours:     changed.Hours,
		CreatedAt: testRoom("room-1", "Meeting").CreatedAt,
	}
	if !reflect.DeepEqual(stored, want) || !reflect.DeepEqual(replaced.Room, want) {
		t.Fatalf("stored room = %+v, returned = %+v, want %+v", stored, replaced, want)
	}
}

func TestReplaceRoomAcceptsOwnNameInAnotherCaseAndFreedName(t *testing.T) {
	fixture := openTestStore(t)
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustCreateRoom(t, fixture.store, "room-2", "Board", 2)
	mustSoftDeleteRoom(t, fixture.db, "room-2")
	renamingTo := func(name string) func(booking.RoomEditView) (booking.RoomReplaceOutcome, error) {
		return func(view booking.RoomEditView) (booking.RoomReplaceOutcome, error) {
			room := view.Room
			room.Name = name
			return booking.RoomReplaceOutcome{Room: room}, nil
		}
	}

	for _, name := range []string{"MEETING", "Board"} {
		_, err := fixture.store.ReplaceRoom(context.Background(), booking.RoomReplace{
			ID:          "room-1",
			StartsAfter: editNow(),
			Decide:      renamingTo(name),
		})
		if err != nil {
			t.Fatalf("ReplaceRoom to %q: %v", name, err)
		}
	}
}

func TestDeleteRoomHidesRoomAndKeepsItsBookings(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustInsertBooking(t, fixture.db, bookingFixture{
		id: "booking-1", roomID: "room-1", accountID: "account-a", startSeconds: tomorrowAt(10).Unix(), state: "confirmed", createdSeconds: bookingTestNow().Unix(),
	})
	decided := false

	err := fixture.store.DeleteRoom(context.Background(), booking.RoomDelete{
		ID:          "room-1",
		StartsAfter: editNow(),
		DeletedAt:   editNow(),
		Decide: func(booking.RoomEditView) ([]booking.WaitingEntry, error) {
			decided = true
			return nil, nil
		},
	})
	if err != nil {
		t.Fatalf("DeleteRoom: %v", err)
	}
	if !decided {
		t.Fatal("DeleteRoom did not call Decide")
	}

	rooms, err := fixture.store.Rooms(context.Background())
	if err != nil {
		t.Fatalf("Rooms: %v", err)
	}
	if len(rooms) != 0 {
		t.Fatalf("Rooms = %v, want the deleted room absent", rooms)
	}
	if _, err := fixture.store.RoomByID(context.Background(), "room-1"); err != booking.ErrRoomNotFound {
		t.Fatalf("RoomByID error = %v, want ErrRoomNotFound", err)
	}
	listings, err := fixture.store.BookingsOf(context.Background(), "account-a", tomorrowAt(0), tomorrowAt(23))
	if err != nil {
		t.Fatalf("BookingsOf: %v", err)
	}
	if len(listings) != 1 || listings[0].RoomName != "Meeting" {
		t.Fatalf("BookingsOf = %+v, want the booking with room name Meeting", listings)
	}

	mustCreateRoom(t, fixture.store, "room-2", "Meeting", 2)
}
