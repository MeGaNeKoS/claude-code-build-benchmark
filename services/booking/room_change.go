package booking

import (
	"context"
	"fmt"
	"time"
)

const MaxListedStrandedSlots = 20

type SlotCount struct {
	Start     time.Time
	Confirmed int
}

type RoomEditView struct {
	Room        Room
	FutureSlots []SlotCount
	Waiting     []WaitingEntry
	Queues      []SlotQueue
}

type RoomReplaceOutcome struct {
	Room      Room
	Promotion Promotion
}

type RoomReplace struct {
	ID          RoomID
	StartsAfter time.Time
	Decide      func(view RoomEditView) (RoomReplaceOutcome, error)
}

type RoomDelete struct {
	ID          RoomID
	StartsAfter time.Time
	DeletedAt   time.Time
	Decide      func(view RoomEditView) ([]WaitingEntry, error)
}

type EditStrandsBookingsError struct {
	Slots []time.Time
	Total int
}

func (e *EditStrandsBookingsError) Error() string {
	return fmt.Sprintf("booking: edit strands %d booked slots", e.Total)
}

func (s *Service) ReplaceRoom(ctx context.Context, id RoomID, input RoomInput) (Room, error) {
	checked, err := checkRoom(input)
	if err != nil {
		return Room{}, err
	}
	now := s.now()
	decide := func(view RoomEditView) (RoomReplaceOutcome, error) {
		return replacedRoom(view, checked, s.location, promotionClock{at: now, newID: s.newID})
	}
	outcome, err := s.store.ReplaceRoom(ctx, RoomReplace{ID: id, StartsAfter: now, Decide: decide})
	return outcome.Room, err
}

func (s *Service) DeleteRoom(ctx context.Context, id RoomID) error {
	now := s.now()
	decide := func(view RoomEditView) ([]WaitingEntry, error) {
		if err := checkRoomDeletable(view); err != nil {
			return nil, err
		}
		return dropEntries(view.Waiting, now)
	}
	return s.store.DeleteRoom(ctx, RoomDelete{ID: id, StartsAfter: now, DeletedAt: now, Decide: decide})
}

func strandedSlots(room Room, future []SlotCount, location *time.Location) []time.Time {
	var stranded []time.Time
	for _, slot := range future {
		if slotStranded(room, slot, location) {
			stranded = append(stranded, slot.Start)
		}
	}
	return stranded
}

func slotStranded(room Room, slot SlotCount, location *time.Location) bool {
	return slot.Confirmed > room.Capacity || !slotOpen(room.Hours, slot.Start, location)
}

func replacedRoom(view RoomEditView, input RoomInput, location *time.Location, clock promotionClock) (RoomReplaceOutcome, error) {
	candidate := roomWithInput(view.Room, input)
	stranded := strandedSlots(candidate, view.FutureSlots, location)
	if len(stranded) > 0 {
		return RoomReplaceOutcome{}, newStrandsError(stranded)
	}
	if candidate.Capacity <= view.Room.Capacity {
		return RoomReplaceOutcome{Room: candidate}, nil
	}
	promotion, err := promoteQueues(view.Queues, candidate.Capacity, clock)
	if err != nil {
		return RoomReplaceOutcome{}, err
	}
	return RoomReplaceOutcome{Room: candidate, Promotion: promotion}, nil
}

func roomWithInput(room Room, input RoomInput) Room {
	room.Name = input.Name
	room.Capacity = input.Capacity
	room.Hours = input.Hours
	return room
}

func newStrandsError(stranded []time.Time) *EditStrandsBookingsError {
	listed := stranded
	if len(listed) > MaxListedStrandedSlots {
		listed = listed[:MaxListedStrandedSlots]
	}
	return &EditStrandsBookingsError{Slots: listed, Total: len(stranded)}
}

func checkRoomDeletable(view RoomEditView) error {
	for _, slot := range view.FutureSlots {
		if slot.Confirmed > 0 {
			return ErrRoomHasFutureBookings
		}
	}
	return nil
}
