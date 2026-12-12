package reservations

import (
	"context"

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
		if _, err := writer.ActiveRoom(replacement.ID); err != nil {
			return err
		}
		return writer.ReplaceRoom(replacement)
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
		if _, err := writer.ActiveRoom(id); err != nil {
			return err
		}
		return writer.DeleteRoom(id, s.now())
	})
}

func (s *Service) Day(ctx context.Context, filter DayFilter) ([]DayRoom, error) {
	rooms, err := s.store.Rooms(ctx, filter.RoomID)
	if err != nil {
		return nil, err
	}
	if filter.RoomID != nil && len(rooms) == 0 {
		return nil, ErrNotFound
	}
	day := make([]DayRoom, 0, len(rooms))
	for _, room := range rooms {
		day = append(day, DayRoom{Room: room, Slots: slotsOnDay(room.Ranges, filter.Date, s.zone)})
	}
	return day, nil
}
