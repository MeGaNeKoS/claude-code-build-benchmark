package scheduling

import (
	"context"
	"slices"
	"time"
)

func (s *Service) UpdateRoom(ctx context.Context, id RoomID, request RoomSpecRequest) (Room, error) {
	spec, err := NewRoomSpec(request)
	if err != nil {
		return Room{}, err
	}
	now := s.clock.Now()
	var updated Room
	err = s.store.InTransaction(ctx, func(tx Tx) error {
		current, err := tx.FindActiveRoom(ctx, id)
		if err != nil {
			return err
		}
		bookings, err := tx.UnstartedConfirmedBookingsOfRoom(ctx, current.ID, now)
		if err != nil {
			return err
		}
		if stranded := s.grid.strandedSlotStarts(bookings, spec); len(stranded) > 0 {
			return &RoomChangeStrandsBookingsError{SlotStarts: s.grid.localInstants(stranded)}
		}
		replaced, err := tx.ReplaceRoom(ctx, current.ID, spec)
		if err != nil {
			return err
		}
		updated = replaced
		if !isCapacityRaise(current.Capacity, replaced.Capacity) {
			return nil
		}
		return fillWaitedSlots(ctx, tx, replaced, now)
	})
	if err != nil {
		return Room{}, err
	}
	return updated, nil
}

func (s *Service) DeleteRoom(ctx context.Context, id RoomID) error {
	now := s.clock.Now()
	return s.store.InTransaction(ctx, func(tx Tx) error {
		room, err := tx.FindActiveRoom(ctx, id)
		if err != nil {
			return err
		}
		bookings, err := tx.UnstartedConfirmedBookingsOfRoom(ctx, room.ID, now)
		if err != nil {
			return err
		}
		if len(bookings) > 0 {
			return ErrRoomHasFutureBookings
		}
		return tx.MarkRoomDeleted(ctx, room.ID, now)
	})
}

func (g Grid) strandedSlotStarts(bookings []Booking, spec RoomSpec) []SlotStart {
	confirmedSeats := make(map[time.Time]int, len(bookings))
	for _, booking := range bookings {
		confirmedSeats[booking.SlotStart.Time()]++
	}
	var stranded []SlotStart
	for _, booking := range bookings {
		fitsHours := g.isWithinOpeningHours(spec.Hours, booking.SlotStart)
		fitsCapacity := confirmedSeats[booking.SlotStart.Time()] <= int(spec.Capacity)
		if fitsHours && fitsCapacity {
			continue
		}
		stranded = append(stranded, booking.SlotStart)
	}
	return slices.CompactFunc(stranded, func(a, b SlotStart) bool {
		return a.Time().Equal(b.Time())
	})
}

func (g Grid) localInstants(slots []SlotStart) []time.Time {
	instants := make([]time.Time, len(slots))
	for i, slot := range slots {
		instants[i] = g.LocalInstant(slot)
	}
	return instants
}

func isCapacityRaise(old, updated Capacity) bool {
	return updated > old
}

func fillWaitedSlots(ctx context.Context, tx Tx, room Room, now time.Time) error {
	slots, err := tx.WaitedSlotStartsOfRoom(ctx, room.ID, now)
	if err != nil {
		return err
	}
	for _, slot := range slots {
		if err := fillFreedSeats(ctx, tx, room, slot, now); err != nil {
			return err
		}
	}
	return nil
}
