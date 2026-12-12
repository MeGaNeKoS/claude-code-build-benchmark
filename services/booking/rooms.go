package booking

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Room struct {
	ID       int64
	Name     string
	Capacity int
	Hours    []Period
}

type Period struct {
	Weekday, Start, End int
}

type RoomChange struct {
	ID       int64
	Name     *string
	Capacity *int
	Hours    *[]Period
}

func (s *Service) Rooms(ctx context.Context) (rooms []Room, err error) {
	err = s.store.View(ctx, func(r Reader) error {
		rooms, err = r.Rooms()
		return err
	})
	return
}

func (s *Service) Room(ctx context.Context, id int64) (room Room, err error) {
	err = s.store.View(ctx, func(r Reader) error {
		room, err = r.Room(id)
		return err
	})
	return
}

func (s *Service) SaveRoom(ctx context.Context, change RoomChange) (room Room, err error) {
	err = s.store.Change(ctx, func(tx Writer) error {
		if change.ID != 0 {
			room, err = tx.Room(change.ID)
			if err != nil {
				return err
			}
		}
		if err := change.apply(&room); err != nil {
			return err
		}
		if room.ID != 0 {
			if err := s.protectBookings(tx, room); err != nil {
				return err
			}
		}
		room.ID, err = tx.SaveRoom(room)
		if err != nil {
			return err
		}
		return s.reconcile(tx, room)
	})
	return
}

func (s *Service) Retire(ctx context.Context, id int64) error {
	return s.store.Change(ctx, func(tx Writer) error {
		if _, err := tx.Room(id); err != nil {
			return err
		}
		if err := s.protectBookings(tx, Room{ID: id}); err != nil {
			return err
		}
		if err := s.reconcile(tx, Room{ID: id}); err != nil {
			return err
		}
		return tx.Retire(id, s.now())
	})
}

func (c RoomChange) apply(room *Room) error {
	if c.Name == nil && c.Capacity == nil && c.Hours == nil {
		return invalid("room", "empty_edit", "Provide at least one room field.")
	}
	if c.Name != nil {
		if strings.IndexFunc(*c.Name, unicode.IsControl) >= 0 {
			return invalid("name", "invalid_name", "Room names cannot contain controls.")
		}
		room.Name = strings.TrimSpace(*c.Name)
	}
	if room.Name == "" || utf8.RuneCountInString(room.Name) > 100 {
		return invalid("name", "invalid_name", "Use 1 to 100 characters for the room name.")
	}
	if c.Capacity != nil {
		room.Capacity = *c.Capacity
	}
	if room.Capacity < 1 {
		return invalid("capacity", "invalid_capacity", "Capacity must be positive.")
	}
	if c.Hours != nil {
		room.Hours = *c.Hours
	}
	if room.Hours == nil {
		return invalid("opening_hours", "missing_hours", "Provide opening_hours. An empty list closes all days.")
	}
	return validateHours(room.Hours)
}

func validateHours(hours []Period) error {
	slices.SortFunc(hours, func(a, b Period) int { return cmp.Or(cmp.Compare(a.Weekday, b.Weekday), cmp.Compare(a.Start, b.Start)) })
	var previous Period
	for _, h := range hours {
		if h.Weekday < 1 || h.Weekday > 7 || h.Start < 0 || h.Start >= h.End || h.End > 24 {
			return invalid("opening_hours", "invalid_hours", "Use weekdays 1 through 7 and whole hours with 0 <= start < end <= 24.")
		}
		if h.Weekday == previous.Weekday && h.Start < previous.End {
			return invalid("opening_hours", "overlap", "Opening hours overlap.")
		}
		previous = h
	}
	return nil
}
