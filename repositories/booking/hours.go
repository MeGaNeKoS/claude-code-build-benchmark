package booking

import (
	"fmt"
	"strings"
	"time"

	"roombooking/services/booking"
)

const (
	hoursEntrySeparator = ";"
	hoursEntryFormat    = "%d:%d-%d"
)

func encodeHours(hours booking.OpeningHours) (string, error) {
	entries := make([]string, 0, len(hours))
	for day := time.Sunday; day <= time.Saturday; day++ {
		dayHours, open := hours[day]
		if !open {
			continue
		}
		entries = append(entries, fmt.Sprintf(hoursEntryFormat, int(day), dayHours.Open, dayHours.Close))
	}
	return strings.Join(entries, hoursEntrySeparator), nil
}

func decodeHours(text string) (booking.OpeningHours, error) {
	hours := booking.OpeningHours{}
	if text == "" {
		return hours, nil
	}
	for _, entry := range strings.Split(text, hoursEntrySeparator) {
		var weekday, openHour, closeHour int
		if _, err := fmt.Sscanf(entry, hoursEntryFormat, &weekday, &openHour, &closeHour); err != nil {
			return nil, fmt.Errorf("bookingrepo: malformed opening hours entry %q: %w", entry, err)
		}
		if weekday < int(time.Sunday) || weekday > int(time.Saturday) {
			return nil, fmt.Errorf("bookingrepo: weekday %d in opening hours entry %q is outside %d to %d",
				weekday, entry, int(time.Sunday), int(time.Saturday))
		}
		if !hourInRange(openHour) || !hourInRange(closeHour) {
			return nil, fmt.Errorf("bookingrepo: hour in opening hours entry %q is outside %d to %d",
				entry, booking.FirstHour, booking.LastHour)
		}
		hours[time.Weekday(weekday)] = booking.DayHours{
			Open:  booking.Hour(openHour),
			Close: booking.Hour(closeHour),
		}
	}
	return hours, nil
}

func hourInRange(hour int) bool {
	return int(booking.FirstHour) <= hour && hour <= int(booking.LastHour)
}
