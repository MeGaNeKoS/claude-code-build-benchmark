package scheduling

import "time"

const (
	slotLength         = time.Hour
	bookingHorizonDays = 30
)

type SlotStart struct {
	instant time.Time
}

func (s SlotStart) Time() time.Time {
	return s.instant.UTC()
}

func (s SlotStart) End() time.Time {
	return s.instant.Add(slotLength).UTC()
}

type Grid struct {
	location *time.Location
}

func NewGrid(location *time.Location) Grid {
	return Grid{location: location}
}

func (g Grid) ParseSlotStart(raw time.Time) (SlotStart, error) {
	if !g.isWholeHourWithSystemOffset(raw) {
		return SlotStart{}, ErrSlotNotOnHour
	}
	return SlotStart{instant: raw.UTC()}, nil
}

func (g Grid) isWholeHourWithSystemOffset(raw time.Time) bool {
	local := raw.In(g.location)
	_, systemOffset := local.Zone()
	_, writtenOffset := raw.Zone()
	return writtenOffset == systemOffset &&
		local.Minute() == 0 && local.Second() == 0 && local.Nanosecond() == 0
}

func (g Grid) CheckBookableSlot(hours OpeningHours, slot SlotStart, now time.Time) error {
	if hasStarted(slot, now) {
		return ErrSlotStarted
	}
	if g.isBeyondHorizon(slot, now) {
		return ErrSlotTooFarAhead
	}
	if !g.isWithinOpeningHours(hours, slot) {
		return ErrOutsideOpeningHours
	}
	return nil
}

func hasStarted(slot SlotStart, now time.Time) bool {
	return !slot.instant.After(now)
}

func (g Grid) isBeyondHorizon(slot SlotStart, now time.Time) bool {
	slotDay := calendarDay(slot.instant.In(g.location))
	today := calendarDay(now.In(g.location))
	return slotDay.After(today.AddDate(0, 0, bookingHorizonDays))
}

func calendarDay(local time.Time) time.Time {
	year, month, day := local.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func (g Grid) isWithinOpeningHours(hours OpeningHours, slot SlotStart) bool {
	local := slot.instant.In(g.location)
	span, open := hours[local.Weekday()]
	return open && span.Open <= local.Hour() && local.Hour() < span.Close
}
