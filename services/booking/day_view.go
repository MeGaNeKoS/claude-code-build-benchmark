package booking

import (
	"context"
	"fmt"
	"time"

	"roombooking/services/accounts"
)

type SlotBooking struct {
	ID    BookingID
	Email accounts.Email
}

type DaySlot struct {
	Start    time.Time
	End      time.Time
	Capacity int
	Taken    int
	Bookings []SlotBooking
}

func (s *Service) DayView(ctx context.Context, caller accounts.Caller, roomID RoomID, date LocalDate) ([]DaySlot, error) {
	room, err := s.store.RoomByID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	starts := slotsOn(room.Hours, date, s.location)
	from, to := date.startIn(s.location), date.addDays(1).startIn(s.location)
	confirmed, err := s.store.ConfirmedBookingsInRoom(ctx, roomID, from, to)
	if err != nil {
		return nil, err
	}
	slots := daySlots(room, starts, confirmed)
	if caller.Role != accounts.RoleAdmin {
		return slots, nil
	}
	return s.withBookingEmails(ctx, slots, confirmed)
}

func daySlots(room Room, starts []time.Time, confirmed []Booking) []DaySlot {
	slots := make([]DaySlot, 0, len(starts))
	for _, start := range starts {
		slots = append(slots, DaySlot{
			Start:    start,
			End:      start.Add(slotLength),
			Capacity: room.Capacity,
			Taken:    len(bookingsStartingAt(confirmed, start)),
		})
	}
	return slots
}

func (s *Service) withBookingEmails(ctx context.Context, slots []DaySlot, confirmed []Booking) ([]DaySlot, error) {
	emails, err := s.emails.EmailsByID(ctx, distinctAccounts(confirmed))
	if err != nil {
		return nil, err
	}
	for index := range slots {
		bookings, err := slotBookings(bookingsStartingAt(confirmed, slots[index].Start), emails)
		if err != nil {
			return nil, err
		}
		slots[index].Bookings = bookings
	}
	return slots, nil
}

func slotBookings(confirmed []Booking, emails map[accounts.AccountID]accounts.Email) ([]SlotBooking, error) {
	listed := make([]SlotBooking, 0, len(confirmed))
	for _, booking := range confirmed {
		email, err := bookingEmail(booking, emails)
		if err != nil {
			return nil, err
		}
		listed = append(listed, SlotBooking{ID: booking.ID, Email: email})
	}
	return listed, nil
}

func bookingEmail(booking Booking, emails map[accounts.AccountID]accounts.Email) (accounts.Email, error) {
	email, known := emails[booking.Account]
	if !known {
		return "", fmt.Errorf("booking: no email for the account of booking %s", booking.ID)
	}
	return email, nil
}

func bookingsStartingAt(bookings []Booking, start time.Time) []Booking {
	var starting []Booking
	for _, booking := range bookings {
		if booking.Start.Equal(start) {
			starting = append(starting, booking)
		}
	}
	return starting
}

func distinctAccounts(bookings []Booking) []accounts.AccountID {
	seen := map[accounts.AccountID]bool{}
	var ids []accounts.AccountID
	for _, booking := range bookings {
		if !seen[booking.Account] {
			seen[booking.Account] = true
			ids = append(ids, booking.Account)
		}
	}
	return ids
}
