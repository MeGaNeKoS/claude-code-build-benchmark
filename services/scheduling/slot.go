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
	_, systemOffset := raw.In(g.location).Zone()
	_, writtenOffset := raw.Zone()
	return writtenOffset == systemOffset && g.isOnLocalHour(raw)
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

type LocalDate struct {
	Year  int
	Month time.Month
	Day   int
}

func earliestUnendedSlotStart(now time.Time) time.Time {
	return now.Add(-slotLength)
}

func SlotStartFromStored(instant time.Time) SlotStart {
	return SlotStart{instant: instant.UTC()}
}

func (g Grid) DayBounds(date LocalDate) (from, to time.Time) {
	start := time.Date(date.Year, date.Month, date.Day, 0, 0, 0, 0, g.location)
	next := time.Date(date.Year, date.Month, date.Day+1, 0, 0, 0, 0, g.location)
	return start.UTC(), next.UTC()
}

func (g Grid) SlotsOn(date LocalDate, hours OpeningHours) []SlotStart {
	from, to := g.DayBounds(date)
	slots := []SlotStart{}
	for instant := from; instant.Before(to); instant = instant.Add(slotLength) {
		slot := SlotStart{instant: instant}
		if g.isOnLocalHour(instant) && g.isWithinOpeningHours(hours, slot) {
			slots = append(slots, slot)
		}
	}
	return slots
}

func (g Grid) isOnLocalHour(instant time.Time) bool {
	local := instant.In(g.location)
	return local.Minute() == 0 && local.Second() == 0 && local.Nanosecond() == 0
}

func (g Grid) LocalInstant(slot SlotStart) time.Time {
	return slot.instant.In(g.location)
}

func (g Grid) isWithinOpeningHours(hours OpeningHours, slot SlotStart) bool {
	local := slot.instant.In(g.location)
	span, open := hours[local.Weekday()]
	return open && span.Open <= local.Hour() && local.Hour() < span.Close
}
