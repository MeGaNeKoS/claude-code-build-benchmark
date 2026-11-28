package booking

import "time"

const maxBookingDaysAhead = 30

type SlotView struct {
	Room          Room
	Confirmed     int
	HolderHasHour bool
}

func checkBooking(view SlotView, start, now time.Time, location *time.Location) error {
	if !onHour(start, location) {
		return ErrSlotNotOnHour
	}
	if !slotOpen(view.Room.Hours, start, location) {
		return ErrSlotClosed
	}
	if !start.After(now) {
		return ErrSlotStarted
	}
	lastBookableDate := localDateOf(now, location).addDays(maxBookingDaysAhead)
	if localDateOf(start, location).isAfter(lastBookableDate) {
		return ErrSlotTooFarAhead
	}
	if view.HolderHasHour {
		return ErrAlreadyBookedThisHour
	}
	if view.Confirmed >= view.Room.Capacity {
		return ErrSlotFull
	}
	return nil
}
