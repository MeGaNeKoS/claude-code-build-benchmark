package booking

import (
	"fmt"
	"time"
)

type Count struct {
	Start time.Time
	Taken int
}

func (s *Service) protectBookings(tx Reader, proposed Room) error {
	future, err := tx.Future(proposed.ID, s.now())
	if err != nil {
		return err
	}
	for _, count := range future {
		count.Start = count.Start.In(s.zone)
		if err := count.check(proposed); err != nil {
			return err
		}
	}
	return nil
}

func (c Count) check(proposed Room) error {
	reason := ""
	switch {
	case proposed.Capacity == 0:
		reason = "retire the room"
	case !proposed.open(c.Start):
		reason = "close the slot"
	case c.Taken > proposed.Capacity:
		reason = fmt.Sprintf("reduce capacity to %d", proposed.Capacity)
	default:
		return nil
	}
	return conflict("stranded_bookings", fmt.Sprintf("Cannot %s. At %s there are %d confirmed bookings.", reason, c.Start.Format(time.RFC3339), c.Taken))
}
