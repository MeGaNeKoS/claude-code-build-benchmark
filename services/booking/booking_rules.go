package booking

import "time"

const maxBookingDaysAhead = 30

type SlotView struct {
	Room          Room
	Confirmed     int
	HolderHasHour bool
	HolderWaiting []WaitingEntry
}

func checkBooking(view SlotView, start, now time.Time, location *time.Location) error {
	if err := checkSlotTime(view.Room, start, now, location); err != nil {
		return err
	}
	if view.HolderHasHour {
		return ErrAlreadyBookedThisHour
	}
	if view.Confirmed >= view.Room.Capacity {
		return ErrSlotFull
	}
	return nil
}

func checkSlotTime(room Room, start, now time.Time, location *time.Location) error {
	if !onHour(start, location) {
		return ErrSlotNotOnHour
	}
	if !slotOpen(room.Hours, start, location) {
		return ErrSlotClosed
	}
	if !start.After(now) {
		return ErrSlotStarted
	}
	lastBookableDate := localDateOf(now, location).addDays(maxBookingDaysAhead)
	if localDateOf(start, location).isAfter(lastBookableDate) {
		return ErrSlotTooFarAhead
	}
	return nil
}
