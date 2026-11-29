package booking

import "time"

const bookingWindow = 720 * time.Hour

func checkBookable(slot Slot, hours WeeklyHours, now time.Time, location *time.Location) error {
	if !slot.Start().After(now) {
		return ErrSlotStarted
	}
	if slot.Start().After(now.Add(bookingWindow)) {
		return ErrBeyondBookingWindow
	}
	if !insideOpeningHours(slot, hours, location) {
		return ErrOutsideOpeningHours
	}
	return nil
}

func insideOpeningHours(slot Slot, hours WeeklyHours, location *time.Location) bool {
	local := slot.Start().In(location)
	day := hours[local.Weekday()]
	if day.Closed {
		return false
	}
	return local.Hour() >= day.Open && local.Hour() < day.Close
}
