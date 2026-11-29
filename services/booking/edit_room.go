package booking

import (
	"context"
	"fmt"
	"time"

	"roombooking/services/accounts"
)

type RoomUpdate struct {
	ID      RoomID
	Input   RoomInput
	NameKey string
}

type RoomEdit struct {
	ID    RoomID
	Input RoomInput
}

type RoomEditStrandsBookingsError struct {
	Affected int
}

func (e *RoomEditStrandsBookingsError) Error() string {
	return fmt.Sprintf("the edit would strand %d confirmed bookings", e.Affected)
}

func (s *Service) EditRoom(ctx context.Context, caller accounts.Caller, edit RoomEdit) (Room, error) {
	if err := requireAdmin(caller); err != nil {
		return Room{}, err
	}
	checked, err := checkRoomInput(edit.Input)
	if err != nil {
		return Room{}, err
	}
	var edited Room
	err = s.store.Atomically(ctx, func(tx Tx) error {
		room, err := s.editRoomInTransaction(ctx, tx, RoomUpdate{ID: edit.ID, Input: checked, NameKey: roomNameKey(checked.Name)})
		edited = room
		return err
	})
	if err != nil {
		return Room{}, err
	}
	return edited, nil
}

func (s *Service) editRoomInTransaction(ctx context.Context, tx Tx, update RoomUpdate) (Room, error) {
	previous, err := tx.FindLiveRoom(ctx, update.ID)
	if err != nil {
		return Room{}, err
	}
	futureCounts, err := tx.FutureConfirmedCounts(ctx, update.ID, s.clock())
	if err != nil {
		return Room{}, err
	}
	if affected := strandedBookings(futureCounts, update.Input, s.location); affected > 0 {
		return Room{}, &RoomEditStrandsBookingsError{Affected: affected}
	}
	updated, err := tx.UpdateRoom(ctx, update)
	if err != nil {
		return Room{}, err
	}
	if updated.Capacity > previous.Capacity {
		if err := promoteIntoNewSeats(ctx, tx, updated, s.clock()); err != nil {
			return Room{}, err
		}
	}
	return updated, nil
}

func strandedBookings(counts map[int64]int, input RoomInput, location *time.Location) int {
	affected := 0
	for slotStart, taken := range counts {
		if !insideOpeningHours(SlotAt(slotStart), input.Hours, location) {
			affected += taken
			continue
		}
		affected += max(0, taken-input.Capacity)
	}
	return affected
}
