package booking

import (
	"context"
	"errors"
	"time"
)

func (s *Service) Cancel(ctx context.Context, key Ownership) error {
	return s.store.Change(ctx, func(tx Writer) error {
		item, err := tx.Owned(key)
		if err != nil {
			return err
		}
		item.localize(s.zone)
		now := s.now().In(s.zone)
		if err := item.editable(now); err != nil {
			return err
		}
		item.Status = Cancelled
		item.CancelledAt = &now
		return s.release(tx, item, item.Slot)
	})
}

func (s *Service) Move(ctx context.Context, key Ownership, destination Slot) (item Reservation, err error) {
	err = s.store.Change(ctx, func(tx Writer) error {
		item, err = tx.Owned(key)
		if err != nil {
			return err
		}
		item.localize(s.zone)
		if err := item.editable(s.now()); err != nil {
			return err
		}
		source := item.Slot
		if source.RoomID == destination.RoomID && source.Start.Equal(destination.Start) {
			return invalid("start", "unchanged_destination", "Choose a different room or hour. Your original booking remains.")
		}
		item.Slot = destination
		if err := s.checkDestination(tx, item.Request, item.ID); err != nil {
			return moveRefusal(err)
		}
		return s.release(tx, item, source)
	})
	return
}

func moveRefusal(err error) error {
	refusal, ok := errors.AsType[*Refusal](err)
	if !ok {
		return err
	}
	copy := *refusal
	copy.Detail += " Your original booking remains."
	return &copy
}

func (item Reservation) editable(now time.Time) error {
	switch item.Status {
	case Cancelled:
		return conflict("already_cancelled", "This booking has already been cancelled.")
	case Confirmed:
		return checkWindow(item.Start, now)
	default:
		return errors.New("unrecognized booking state")
	}
}

func (s *Service) release(tx Writer, item Reservation, source Slot) error {
	now := s.now()
	if err := checkWindow(source.Start, now); err != nil {
		return err
	}
	if err := checkWindow(item.Start, now); err != nil {
		return moveRefusal(err)
	}
	if err := tx.Update(item); err != nil {
		return err
	}
	if err := tx.Expire(now); err != nil {
		return err
	}
	room, err := tx.Room(source.RoomID)
	if err != nil {
		return err
	}
	return s.promote(tx, source, room.Capacity)
}
