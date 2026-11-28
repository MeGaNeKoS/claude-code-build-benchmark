package booking

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"roombooking/services/booking"
)

type dayHoursJSON struct {
	Open  booking.Hour `json:"open"`
	Close booking.Hour `json:"close"`
}

func encodeHours(hours booking.OpeningHours) (string, error) {
	days := make(map[string]dayHoursJSON, len(hours))
	for day, dayHours := range hours {
		days[strconv.Itoa(int(day))] = dayHoursJSON{Open: dayHours.Open, Close: dayHours.Close}
	}
	text, err := json.Marshal(days)
	if err != nil {
		return "", err
	}
	return string(text), nil
}

func decodeHours(text string) (booking.OpeningHours, error) {
	var days map[string]dayHoursJSON
	if err := json.Unmarshal([]byte(text), &days); err != nil {
		return nil, fmt.Errorf("bookingrepo: opening hours are not JSON: %w", err)
	}
	hours := make(booking.OpeningHours, len(days))
	for key, dayHours := range days {
		weekday, err := strconv.Atoi(key)
		if err != nil || strconv.Itoa(weekday) != key || weekday < int(time.Sunday) || weekday > int(time.Saturday) {
			return nil, fmt.Errorf("bookingrepo: opening hours day %q is not a weekday number from %d to %d",
				key, int(time.Sunday), int(time.Saturday))
		}
		if !hourInRange(dayHours.Open) || !hourInRange(dayHours.Close) {
			return nil, fmt.Errorf("bookingrepo: opening hours for day %q are outside %d to %d",
				key, booking.FirstHour, booking.LastHour)
		}
		hours[time.Weekday(weekday)] = booking.DayHours{Open: dayHours.Open, Close: dayHours.Close}
	}
	return hours, nil
}

func hourInRange(hour booking.Hour) bool {
	return booking.FirstHour <= hour && hour <= booking.LastHour
}
