package reservations

import (
	"context"
	"time"

	"room-booking/services/accounts"
)

func (s *Service) ListRooms(ctx context.Context) ([]Room, error) {
	return s.store.Rooms(ctx, nil)
}

func (s *Service) Room(ctx context.Context, id RoomID) (Room, error) {
	rooms, err := s.store.Rooms(ctx, &id)
	if err != nil {
		return Room{}, err
	}
	if len(rooms) == 0 {
		return Room{}, ErrNotFound
	}
	return rooms[0], nil
}

func (s *Service) CreateRoom(ctx context.Context, actor accounts.Actor, spec RoomSpec) (Room, error) {
	if err := requireAdmin(actor); err != nil {
		return Room{}, err
	}
	var id RoomID
	err := s.store.Write(ctx, func(writer Writer) error {
		var err error
		id, err = writer.CreateRoom(spec)
		return err
	})
	if err != nil {
		return Room{}, err
	}
	return Room{ID: id, RoomSpec: spec}, nil
}

func (s *Service) EditRoom(ctx context.Context, actor accounts.Actor, replacement Room) (Room, error) {
	if err := requireAdmin(actor); err != nil {
		return Room{}, err
	}
	err := s.store.Write(ctx, func(writer Writer) error {
		now := s.now()
		original, err := writer.ActiveRoom(replacement.ID)
		if err != nil {
			return err
		}
		if err := s.checkFutureBookings(writer, replacement.ID, now, &replacement.RoomSpec); err != nil {
			return err
		}
		if err := writer.ReplaceRoom(replacement); err != nil {
			return err
		}
		return s.reconcileRoomWaitlist(writer, replacement, replacement.Capacity > original.Capacity, now)
	})
	if err != nil {
		return Room{}, err
	}
	return replacement, nil
}

func (s *Service) DeleteRoom(ctx context.Context, actor accounts.Actor, id RoomID) error {
	if err := requireAdmin(actor); err != nil {
		return err
	}
	return s.store.Write(ctx, func(writer Writer) error {
		now := s.now()
		if _, err := writer.ActiveRoom(id); err != nil {
			return err
		}
		if err := s.checkFutureBookings(writer, id, now, nil); err != nil {
			return err
		}
		if err := writer.DeleteRoom(id, now); err != nil {
			return err
		}
		return writer.RemoveRoomWaitlist(id)
	})
}

func (s *Service) checkFutureBookings(writer Writer, id RoomID, now time.Time, replacement *RoomSpec) error {
	occupied, err := writer.FutureOccupancy(id, now)
	if err != nil {
		return err
	}
	for _, slot := range occupied {
		slot.Start = slot.Start.In(s.zone)
		if replacement == nil || slot.Count > replacement.Capacity || !slotIsOpen(replacement.Ranges, slot.Start) {
			return &RoomConflict{RoomID: id, Slot: slot, Replacement: replacement}
		}
	}
	return nil
}
