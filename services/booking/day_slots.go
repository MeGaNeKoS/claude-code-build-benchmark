package booking

import "time"

const midnightLookBack = 3 * time.Hour

type LocalDate struct {
	Year  int
	Month time.Month
	Day   int
}

func daySlots(date LocalDate, hours WeeklyHours, location *time.Location) []Slot {
	dayStart := time.Date(date.Year, date.Month, date.Day, 0, 0, 0, 0, location)
	nextDayStart := time.Date(date.Year, date.Month, date.Day+1, 0, 0, 0, 0, location)
	var slots []Slot
	for instant := dayStart.Add(-midnightLookBack); instant.Before(nextDayStart); instant = instant.Add(SlotLength) {
		if slot, bookable := slotOnDay(instant, date, hours, location); bookable {
			slots = append(slots, slot)
		}
	}
	return slots
}

func slotOnDay(instant time.Time, date LocalDate, hours WeeklyHours, location *time.Location) (Slot, bool) {
	local := instant.In(location)
	if local.Minute() != 0 || local.Second() != 0 || local.Nanosecond() != 0 {
		return Slot{}, false
	}
	if localDateOf(local) != date {
		return Slot{}, false
	}
	slot := SlotAt(instant.Unix())
	return slot, insideOpeningHours(slot, hours, location)
}

func localDateOf(local time.Time) LocalDate {
	return LocalDate{Year: local.Year(), Month: local.Month(), Day: local.Day()}
}
