package booking

import (
	"context"
	"room-booking/services/accounts"
	"time"
)

type Occupancy struct {
	Slot
	Capacity, Taken int
	Emails          []string
}

type ScheduleQuery struct {
	RoomID int64
	Date   string
	Viewer accounts.Principal
}

func (s *Service) Schedule(ctx context.Context, query ScheduleQuery) ([]Occupancy, error) {
	date, err := time.Parse(time.DateOnly, query.Date)
	if err != nil {
		return nil, invalid("date", "invalid_date", "Use a valid date in YYYY-MM-DD format.")
	}
	starts := s.dayStarts(date)
	slots := make([]Occupancy, 0, len(starts))
	err = s.store.View(ctx, func(r Reader) error {
		room, err := r.Room(query.RoomID)
		if err != nil {
			return err
		}
		for _, start := range starts {
			if !room.open(start) {
				continue
			}
			item := Occupancy{Slot: Slot{room.ID, start}, Capacity: room.Capacity}
			if err := item.load(r, query.Viewer.Role); err != nil {
				return err
			}
			slots = append(slots, item)
		}
		return nil
	})
	return slots, err
}

func (o *Occupancy) load(r Reader, role accounts.Role) error {
	var err error
	if role == accounts.Admin {
		o.Emails, err = r.Occupants(o.Slot)
		o.Taken = len(o.Emails)
		return err
	}
	o.Taken, err = r.Taken(o.Slot)
	return err
}

func (s *Service) Available(ctx context.Context, start time.Time) ([]Room, error) {
	available := []Room{}
	err := s.store.View(ctx, func(r Reader) error {
		if err := checkWindow(start, s.now()); err != nil {
			return err
		}
		rooms, err := r.Rooms()
		if err != nil {
			return err
		}
		for _, room := range rooms {
			if !room.open(start) {
				continue
			}
			taken, err := r.Taken(Slot{room.ID, start})
			if err != nil {
				return err
			}
			if taken < room.Capacity {
				available = append(available, room)
			}
		}
		return nil
	})
	return available, err
}
