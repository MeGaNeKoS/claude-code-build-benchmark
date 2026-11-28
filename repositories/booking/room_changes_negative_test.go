package booking

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

func TestReplaceRoomRefusesMissingOrDeletedRoomWithoutDeciding(t *testing.T) {
	rooms := []struct {
		label  string
		roomID booking.RoomID
		setup  func(t *testing.T, fixture testStore)
	}{
		{
			label:  "missing room",
			roomID: "room-missing",
			setup:  func(t *testing.T, fixture testStore) {},
		},
		{
			label:  "deleted room",
			roomID: "room-1",
			setup: func(t *testing.T, fixture testStore) {
				mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
				mustSoftDeleteRoom(t, fixture.db, "room-1")
			},
		},
	}
	for _, row := range rooms {
		t.Run(row.label, func(t *testing.T) {
			fixture := openTestStore(t)
			row.setup(t, fixture)
			decided := false

			_, err := fixture.store.ReplaceRoom(context.Background(), booking.RoomReplace{
				ID:          row.roomID,
				StartsAfter: editNow(),
				Decide: func(booking.RoomEditView) (booking.RoomReplaceOutcome, error) {
					decided = true
					return booking.RoomReplaceOutcome{}, nil
				},
			})

			if !errors.Is(err, booking.ErrRoomNotFound) {
				t.Fatalf("ReplaceRoom error = %v, want ErrRoomNotFound", err)
			}
			if decided {
				t.Fatal("ReplaceRoom called Decide for a room that is not live")
			}
		})
	}
}

func TestReplaceRoomLeavesRoomUnchangedWhenDecideRefuses(t *testing.T) {
	fixture := openTestStore(t)
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)

	_, err := fixture.store.ReplaceRoom(context.Background(), booking.RoomReplace{
		ID:          "room-1",
		StartsAfter: editNow(),
		Decide: func(booking.RoomEditView) (booking.RoomReplaceOutcome, error) {
			return booking.RoomReplaceOutcome{Room: booking.Room{ID: "room-1", Name: "Boardroom", Capacity: 9}}, errRefusedByRule
		},
	})

	if err != errRefusedByRule {
		t.Fatalf("ReplaceRoom error = %v, want the Decide error unchanged", err)
	}
	stored, err := fixture.store.RoomByID(context.Background(), "room-1")
	if err != nil {
		t.Fatalf("RoomByID: %v", err)
	}
	if stored.Name != "Meeting" || stored.Capacity != 2 {
		t.Fatalf("stored room = %+v, want the room unchanged", stored)
	}
}

func TestReplaceRoomRefusesNameHeldByLiveRoom(t *testing.T) {
	fixture := openTestStore(t)
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 2)

	_, err := fixture.store.ReplaceRoom(context.Background(), booking.RoomReplace{
		ID:          "room-2",
		StartsAfter: editNow(),
		Decide: func(view booking.RoomEditView) (booking.RoomReplaceOutcome, error) {
			room := view.Room
			room.Name = "MEETING"
			return booking.RoomReplaceOutcome{Room: room}, nil
		},
	})

	if !errors.Is(err, booking.ErrRoomNameTaken) {
		t.Fatalf("ReplaceRoom error = %v, want ErrRoomNameTaken", err)
	}
	stored, err := fixture.store.RoomByID(context.Background(), "room-2")
	if err != nil {
		t.Fatalf("RoomByID: %v", err)
	}
	if stored.Name != "Lab" {
		t.Fatalf("stored name = %q, want Lab", stored.Name)
	}
}

func TestReplaceRoomReturnsStorageBusyWhileWriteLockIsHeld(t *testing.T) {
	fixture := openTestStore(t)
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	holdWriteLock(t, fixture.path)
	decided := false

	results := callsWithin(t, 15*time.Second, []func() error{
		func() error {
			_, err := fixture.store.ReplaceRoom(context.Background(), booking.RoomReplace{
				ID:          "room-1",
				StartsAfter: editNow(),
				Decide: func(view booking.RoomEditView) (booking.RoomReplaceOutcome, error) {
					decided = true
					return booking.RoomReplaceOutcome{Room: view.Room}, nil
				},
			})
			return err
		},
	})

	if !errors.Is(results[0], booking.ErrStorageBusy) {
		t.Fatalf("ReplaceRoom error = %v, want ErrStorageBusy", results[0])
	}
	if decided {
		t.Fatal("ReplaceRoom called Decide without the write lock")
	}
}

func TestDeleteRoomRefusesMissingOrDeletedRoomWithoutDeciding(t *testing.T) {
	rooms := []struct {
		label  string
		roomID booking.RoomID
		setup  func(t *testing.T, fixture testStore)
	}{
		{
			label:  "missing room",
			roomID: "room-missing",
			setup:  func(t *testing.T, fixture testStore) {},
		},
		{
			label:  "deleted room",
			roomID: "room-1",
			setup: func(t *testing.T, fixture testStore) {
				mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
				mustSoftDeleteRoom(t, fixture.db, "room-1")
			},
		},
	}
	for _, row := range rooms {
		t.Run(row.label, func(t *testing.T) {
			fixture := openTestStore(t)
			row.setup(t, fixture)
			decided := false

			err := fixture.store.DeleteRoom(context.Background(), booking.RoomDelete{
				ID:          row.roomID,
				StartsAfter: editNow(),
				DeletedAt:   editNow(),
				Decide: func(booking.RoomEditView) ([]booking.WaitingEntry, error) {
					decided = true
					return nil, nil
				},
			})

			if !errors.Is(err, booking.ErrRoomNotFound) {
				t.Fatalf("DeleteRoom error = %v, want ErrRoomNotFound", err)
			}
			if decided {
				t.Fatal("DeleteRoom called Decide for a room that is not live")
			}
		})
	}
}

func TestDeleteRoomLeavesRoomLiveWhenDecideRefuses(t *testing.T) {
	fixture := openTestStore(t)
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)

	err := fixture.store.DeleteRoom(context.Background(), booking.RoomDelete{
		ID:          "room-1",
		StartsAfter: editNow(),
		DeletedAt:   editNow(),
		Decide:      func(booking.RoomEditView) ([]booking.WaitingEntry, error) { return nil, errRefusedByRule },
	})

	if err != errRefusedByRule {
		t.Fatalf("DeleteRoom error = %v, want the Decide error unchanged", err)
	}
	if _, err := fixture.store.RoomByID(context.Background(), "room-1"); err != nil {
		t.Fatalf("RoomByID after refused delete: %v", err)
	}
}

func TestDeleteRoomReturnsStorageBusyWhileWriteLockIsHeld(t *testing.T) {
	fixture := openTestStore(t)
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	holdWriteLock(t, fixture.path)
	decided := false

	results := callsWithin(t, 15*time.Second, []func() error{
		func() error {
			return fixture.store.DeleteRoom(context.Background(), booking.RoomDelete{
				ID:          "room-1",
				StartsAfter: editNow(),
				DeletedAt:   editNow(),
				Decide: func(booking.RoomEditView) ([]booking.WaitingEntry, error) {
					decided = true
					return nil, nil
				},
			})
		},
	})

	if !errors.Is(results[0], booking.ErrStorageBusy) {
		t.Fatalf("DeleteRoom error = %v, want ErrStorageBusy", results[0])
	}
	if decided {
		t.Fatal("DeleteRoom called Decide without the write lock")
	}
}

func TestDeleteRoomAgainReturnsNotFoundWithoutDeciding(t *testing.T) {
	fixture := openTestStore(t)
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	deleteRoom := func(decide func(booking.RoomEditView) ([]booking.WaitingEntry, error)) error {
		return fixture.store.DeleteRoom(context.Background(), booking.RoomDelete{
			ID:          "room-1",
			StartsAfter: editNow(),
			DeletedAt:   editNow(),
			Decide:      decide,
		})
	}
	if err := deleteRoom(func(booking.RoomEditView) ([]booking.WaitingEntry, error) { return nil, nil }); err != nil {
		t.Fatalf("first DeleteRoom: %v", err)
	}
	decided := false

	err := deleteRoom(func(booking.RoomEditView) ([]booking.WaitingEntry, error) {
		decided = true
		return nil, nil
	})

	if !errors.Is(err, booking.ErrRoomNotFound) {
		t.Fatalf("second DeleteRoom error = %v, want ErrRoomNotFound", err)
	}
	if decided {
		t.Fatal("second DeleteRoom called Decide for a deleted room")
	}
}

func TestEditStrandingAndBookingNeverExceedCapacity(t *testing.T) {
	const rounds = 20
	member := accounts.Caller{ID: "account-b", Role: accounts.RoleMember}
	hours := booking.OpeningHours{time.Monday: {Open: 8, Close: 18}}
	for round := range rounds {
		t.Run(fmt.Sprintf("round %02d", round), func(t *testing.T) {
			fixture := openTestStore(t)
			seedAccounts(t, fixture.db, "account-a", "account-b")
			mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
			mustInsertBooking(t, fixture.db, bookingFixture{
				id: "existing-booking", roomID: "room-1", accountID: "account-a", startSeconds: slotAt(10).Unix(), state: "confirmed", createdSeconds: bookingTestNow().Unix(),
			})
			service := newBookingService(fixture.store, bookingTestNow())

			results := callsWithin(t, 30*time.Second, []func() error{
				func() error {
					_, err := service.Book(context.Background(), member, "room-1", slotAt(10))
					return err
				},
				func() error {
					_, err := service.ReplaceRoom(context.Background(), "room-1", booking.RoomInput{Name: "Meeting", Capacity: 1, Hours: hours})
					return err
				},
			})

			failures := 0
			for _, err := range results {
				if err == nil {
					continue
				}
				failures++
				var strands *booking.EditStrandsBookingsError
				if !errors.As(err, &strands) && !errors.Is(err, booking.ErrSlotFull) {
					t.Fatalf("failed call error = %v, want a stranding edit or ErrSlotFull", err)
				}
			}
			if failures != 1 {
				t.Fatalf("failed calls = %d, want exactly one of the booking and the edit", failures)
			}
			room, err := fixture.store.RoomByID(context.Background(), "room-1")
			if err != nil {
				t.Fatalf("RoomByID: %v", err)
			}
			confirmed := storedBookingCount(t, fixture.db, `SELECT COUNT(*) FROM bookings WHERE room_id = ? AND start_at = ? AND state = 'confirmed'`, "room-1", slotAt(10).Unix())
			if confirmed > room.Capacity {
				t.Fatalf("confirmed bookings at 10:00 = %d, above capacity %d", confirmed, room.Capacity)
			}
		})
	}
}
