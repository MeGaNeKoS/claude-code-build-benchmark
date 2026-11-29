package scheduling

import "time"

const (
	slotLength         = time.Hour
	bookingHorizonDays = 30
)

type SlotStart struct {
	at time.Time
}

func (s SlotStart) Time() time.Time {
	return s.at
}

func (s SlotStart) End() time.Time {
	return s.at.Add(slotLength)
}

func (s SlotStart) equal(other SlotStart) bool {
	return s.at.Equal(other.at)
}

func StoredSlotStart(at time.Time) SlotStart {
	return SlotStart{at: at.UTC()}
}

func parseSlotStart(raw time.Time, location *time.Location) (SlotStart, error) {
	local := raw.In(location)
	if local.Minute() != 0 || local.Second() != 0 || local.Nanosecond() != 0 {
		return SlotStart{}, ErrSlotNotOnGrid
	}
	return SlotStart{at: raw.UTC()}, nil
}

func checkSlotTiming(slot SlotStart, now time.Time, location *time.Location) error {
	if isSlotStarted(slot, now) {
		return ErrSlotStarted
	}
	horizon := now.In(location).AddDate(0, 0, bookingHorizonDays)
	if slot.at.After(horizon) {
		return ErrSlotBeyondHorizon
	}
	return nil
}

func isSlotStarted(slot SlotStart, now time.Time) bool {
	return !slot.at.After(now)
}

func checkOpeningHours(room Room, slot SlotStart, location *time.Location) error {
	if !isWithinOpeningHours(room.Hours, slot, location) {
		return ErrOutsideOpeningHours
	}
	return nil
}

func isWithinOpeningHours(hours OpeningHours, slot SlotStart, location *time.Location) bool {
	local := slot.at.In(location)
	hourRange, open := hours[local.Weekday()]
	if !open {
		return false
	}
	return local.Hour() >= hourRange.Open && local.Hour() < hourRange.Close
}

func hasFreeSeat(confirmed int, capacity Capacity) bool {
	return confirmed < int(capacity)
}
