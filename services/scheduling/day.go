package scheduling

import (
	"time"

	"roombooking/services/accounts"
)

type Date struct {
	Year  int
	Month time.Month
	Day   int
}

type DayBooking struct {
	Slot      SlotStart
	AccountID accounts.AccountID
}

type DaySlot struct {
	Slot       SlotStart
	Capacity   Capacity
	SeatsTaken int
	Bookers    []accounts.Email
}

type DayView struct {
	RoomID RoomID
	Date   Date
	Slots  []DaySlot
}

func dayBounds(date Date, location *time.Location) (start, end time.Time) {
	start = time.Date(date.Year, date.Month, date.Day, 0, 0, 0, 0, location)
	end = time.Date(date.Year, date.Month, date.Day+1, 0, 0, 0, 0, location)
	return start, end
}

func slotsOfDay(date Date, hours OpeningHours, location *time.Location) []SlotStart {
	start, end := dayBounds(date, location)
	var slots []SlotStart
	for at := start; at.Before(end); at = at.Add(slotLength) {
		slot := SlotStart{at: at.UTC()}
		if isWithinOpeningHours(hours, slot, location) {
			slots = append(slots, slot)
		}
	}
	return slots
}

func countBySlot(bookings []DayBooking) map[time.Time]int {
	counts := make(map[time.Time]int, len(bookings))
	for _, booking := range bookings {
		counts[booking.Slot.Time()]++
	}
	return counts
}

func bookersBySlot(bookings []DayBooking, emails map[accounts.AccountID]accounts.Email) map[time.Time][]accounts.Email {
	bookers := make(map[time.Time][]accounts.Email)
	for _, booking := range bookings {
		key := booking.Slot.Time()
		bookers[key] = append(bookers[key], emails[booking.AccountID])
	}
	return bookers
}
