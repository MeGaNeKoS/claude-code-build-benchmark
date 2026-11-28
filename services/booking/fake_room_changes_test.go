package booking

import (
	"context"
	"slices"
	"time"
)

func (f *fakeStore) ReplaceRoom(_ context.Context, replace RoomReplace) (RoomReplaceOutcome, error) {
	f.replaces = append(f.replaces, replace)
	index, err := f.liveRoomIndex(replace.ID)
	if err != nil {
		return RoomReplaceOutcome{}, err
	}
	room := f.rooms[index]
	view := RoomEditView{
		Room:        room,
		FutureSlots: f.futureSlots(replace.ID, replace.StartsAfter),
		Queues:      f.queuesAfter(room, replace.StartsAfter),
	}
	decided, err := replace.Decide(view)
	if err != nil {
		return RoomReplaceOutcome{}, err
	}
	if f.nameKeyTakenByOther(decided.Room.ID, decided.Room.Name) {
		return RoomReplaceOutcome{}, ErrRoomNameTaken
	}
	f.rooms[index] = decided.Room
	if err := f.applyPromotion(decided.Promotion); err != nil {
		return RoomReplaceOutcome{}, err
	}
	return decided, nil
}

func (f *fakeStore) DeleteRoom(_ context.Context, del RoomDelete) error {
	f.deletes = append(f.deletes, del)
	index, err := f.liveRoomIndex(del.ID)
	if err != nil {
		return err
	}
	view := RoomEditView{Room: f.rooms[index], FutureSlots: f.futureSlots(del.ID, del.StartsAfter), Waiting: f.waitingIn(del.ID)}
	dropped, err := del.Decide(view)
	if err != nil {
		return err
	}
	if err := f.endEntries(dropped); err != nil {
		return err
	}
	f.deletedRooms = append(f.deletedRooms, f.rooms[index])
	f.rooms = slices.Delete(f.rooms, index, index+1)
	return nil
}

func (f *fakeStore) liveRoomIndex(id RoomID) (int, error) {
	index := slices.IndexFunc(f.rooms, func(room Room) bool { return room.ID == id })
	if index < 0 {
		return 0, ErrRoomNotFound
	}
	return index, nil
}

func (f *fakeStore) nameKeyTakenByOther(id RoomID, name string) bool {
	return slices.ContainsFunc(f.rooms, func(room Room) bool {
		return room.ID != id && RoomNameKey(room.Name) == RoomNameKey(name)
	})
}

func (f *fakeStore) futureSlots(room RoomID, after time.Time) []SlotCount {
	var slots []SlotCount
	for _, booking := range f.bookings {
		if booking.RoomID != room || booking.State != StateConfirmed || !booking.Start.After(after) {
			continue
		}
		index := slices.IndexFunc(slots, func(slot SlotCount) bool { return slot.Start.Equal(booking.Start) })
		if index < 0 {
			slots = append(slots, SlotCount{Start: booking.Start, Confirmed: 1})
			continue
		}
		slots[index].Confirmed++
	}
	slices.SortFunc(slots, func(a, b SlotCount) int { return a.Start.Compare(b.Start) })
	return slots
}
