package scheduling

import (
	"context"
	"fmt"

	accountsservice "roombooking/services/accounts"
)

type SlotView struct {
	Start    SlotStart
	Capacity Capacity
	Seats    int
	BookedBy []accountsservice.Email
}

type DayView struct {
	RoomID RoomID
	Date   LocalDate
	Slots  []SlotView
}

func (s *Service) DayView(ctx context.Context, viewer accountsservice.Account, roomID RoomID, date LocalDate) (DayView, error) {
	var room Room
	var bookings []Booking
	from, to := s.grid.DayBounds(date)
	err := s.store.InTransaction(ctx, func(tx Tx) error {
		found, err := tx.FindActiveRoom(ctx, roomID)
		if err != nil {
			return err
		}
		room = found
		listed, err := tx.ConfirmedBookingsBetween(ctx, room.ID, from, to)
		if err != nil {
			return err
		}
		bookings = listed
		return nil
	})
	if err != nil {
		return DayView{}, err
	}
	views := slotViews(s.grid.SlotsOn(date, room.Hours), room.Capacity, bookings)
	if viewer.Role == accountsservice.RoleAdmin {
		if err := s.attachBookers(ctx, views, bookings); err != nil {
			return DayView{}, err
		}
	}
	return DayView{RoomID: room.ID, Date: date, Slots: views}, nil
}

func slotViews(slots []SlotStart, capacity Capacity, bookings []Booking) []SlotView {
	views := make([]SlotView, len(slots))
	for i, slot := range slots {
		views[i] = SlotView{Start: slot, Capacity: capacity}
	}
	indexByStart := indexBySlotStart(views)
	for _, booking := range bookings {
		if i, found := indexByStart[booking.SlotStart.Time().Unix()]; found {
			views[i].Seats++
		}
	}
	return views
}

func indexBySlotStart(views []SlotView) map[int64]int {
	indexByStart := make(map[int64]int, len(views))
	for i, view := range views {
		indexByStart[view.Start.Time().Unix()] = i
	}
	return indexByStart
}

func (s *Service) attachBookers(ctx context.Context, views []SlotView, bookings []Booking) error {
	for i := range views {
		views[i].BookedBy = []accountsservice.Email{}
	}
	if len(bookings) == 0 {
		return nil
	}
	emails, err := s.directory.EmailsByID(ctx, bookerIDs(bookings))
	if err != nil {
		return fmt.Errorf("look up booker emails: %w", err)
	}
	indexByStart := indexBySlotStart(views)
	for _, booking := range bookings {
		i, found := indexByStart[booking.SlotStart.Time().Unix()]
		if !found {
			continue
		}
		email, known := emails[booking.AccountID]
		if !known {
			return fmt.Errorf("no email for account %d holding booking %d", booking.AccountID, booking.ID)
		}
		views[i].BookedBy = append(views[i].BookedBy, email)
	}
	return nil
}

func bookerIDs(bookings []Booking) []accountsservice.AccountID {
	seen := make(map[accountsservice.AccountID]struct{}, len(bookings))
	ids := make([]accountsservice.AccountID, 0, len(bookings))
	for _, booking := range bookings {
		if _, duplicate := seen[booking.AccountID]; duplicate {
			continue
		}
		seen[booking.AccountID] = struct{}{}
		ids = append(ids, booking.AccountID)
	}
	return ids
}
