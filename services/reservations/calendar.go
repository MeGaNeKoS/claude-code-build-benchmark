package reservations

import (
	"slices"
	"time"
)

func ParseDate(raw string) (Date, error) {
	return parseDate("date", raw)
}

func parseDate(field, raw string) (Date, error) {
	wall, err := time.Parse(time.DateOnly, raw)
	if err != nil || wall.Format(time.DateOnly) != raw {
		return Date{}, invalidField(field, "date", "Enter a local date in YYYY-MM-DD form.")
	}
	return Date{wall: wall}, nil
}

func (d Date) String() string {
	return d.wall.Format(time.DateOnly)
}

func dateOf(local time.Time) Date {
	year, month, day := local.Date()
	return Date{wall: time.Date(year, month, day, 0, 0, 0, 0, time.UTC)}
}

func offsetsOnDay(date Date, zone *time.Location) []time.Duration {
	var offsets []time.Duration
	from, until := scanBounds(date)
	for cursor := from.In(zone); cursor.Before(until); {
		_, seconds := cursor.Zone()
		offset := time.Duration(seconds) * time.Second
		if !slices.Contains(offsets, offset) {
			offsets = append(offsets, offset)
		}
		_, transition := cursor.ZoneBounds()
		if !transition.After(cursor) {
			break
		}
		cursor = transition
	}
	return offsets
}

func scanBounds(date Date) (time.Time, time.Time) {
	return date.wall.Add(-hoursPerDay * time.Hour), date.wall.Add(2 * hoursPerDay * time.Hour)
}

func slotsOnDay(ranges []OpeningRange, date Date, zone *time.Location) []SlotCount {
	slots := make([]SlotCount, 0, hoursPerDay)
	for _, offset := range offsetsOnDay(date, zone) {
		for hour := range hoursPerDay {
			start := date.wall.Add(time.Duration(hour)*time.Hour - offset).In(zone)
			if dateOf(start) != date || start.Hour() != hour {
				continue
			}
			_, seconds := start.Zone()
			if time.Duration(seconds)*time.Second != offset || !slotIsOpen(ranges, start) {
				continue
			}
			slots = append(slots, SlotCount{Slot: Slot{Start: start, End: start.Add(time.Hour)}})
		}
	}
	slices.SortFunc(slots, func(a, b SlotCount) int { return a.Start.Compare(b.Start) })
	return slots
}

func slotIsOpen(ranges []OpeningRange, start time.Time) bool {
	end := start.Add(time.Hour)
	if !onLocalHour(start) || !onLocalHour(end) {
		return false
	}
	date := dateOf(start)
	for current := start; current.Before(end); current = nextWallBoundary(current) {
		if dateOf(current) != date || !hourIsOpen(ranges, current) {
			return false
		}
	}
	return true
}

func onLocalHour(instant time.Time) bool {
	return instant.Minute() == 0 && instant.Second() == 0 && instant.Nanosecond() == 0
}

func nextWallBoundary(instant time.Time) time.Time {
	elapsed := time.Duration(instant.Minute())*time.Minute + time.Duration(instant.Second())*time.Second + time.Duration(instant.Nanosecond())
	wallHour := instant.Add(time.Hour - elapsed)
	_, transition := instant.ZoneBounds()
	if transition.After(instant) && transition.Before(wallHour) {
		return transition
	}
	return wallHour
}

func hourIsOpen(ranges []OpeningRange, instant time.Time) bool {
	for _, opening := range ranges {
		if opening.Weekday == instant.Weekday() && opening.Open <= instant.Hour() && instant.Hour() < opening.Close {
			return true
		}
	}
	return false
}
