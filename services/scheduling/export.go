package scheduling

import (
	"context"
	"time"

	"roombooking/services/accounts"
)

const (
	maxExportDays = 366
	hoursInDay    = 24
)

type ExportFilter struct {
	From Date
	To   Date
	Room *RoomID
}

type ExportRow struct {
	BookingID   BookingID
	RoomName    RoomName
	Slot        SlotStart
	Email       accounts.Email
	Status      BookingStatus
	CreatedAt   time.Time
	CancelledAt time.Time
}

func (s *Service) ExportBookings(ctx context.Context, caller accounts.Caller, filter ExportFilter, emit func(ExportRow) error) error {
	if err := requireAdmin(caller); err != nil {
		return err
	}
	days, err := exportDays(filter.From, filter.To)
	if err != nil {
		return err
	}
	if filter.Room != nil {
		if err = s.requireRoomEverExisted(ctx, *filter.Room); err != nil {
			return err
		}
	}
	for _, day := range days {
		if err = s.exportDay(ctx, filter.Room, day, emit); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) requireRoomEverExisted(ctx context.Context, id RoomID) error {
	exists, err := s.store.RoomEverExisted(ctx, id)
	if err != nil {
		return err
	}
	if !exists {
		return ErrRoomNotFound
	}
	return nil
}

func (s *Service) exportDay(ctx context.Context, room *RoomID, day Date, emit func(ExportRow) error) error {
	start, end := dayBounds(day, s.location)
	bookings, err := s.store.BookingsBetween(ctx, room, start, end)
	if err != nil {
		return err
	}
	if len(bookings) == 0 {
		return nil
	}
	emails, err := s.directory.EmailsOf(ctx, bookerIDs(bookings))
	if err != nil {
		return err
	}
	for _, booking := range bookings {
		if err = emit(toExportRow(booking, emails)); err != nil {
			return err
		}
	}
	return nil
}

func bookerIDs(bookings []Booking) []accounts.AccountID {
	ids := make([]accounts.AccountID, 0, len(bookings))
	for _, booking := range bookings {
		ids = append(ids, booking.AccountID)
	}
	return ids
}

func toExportRow(booking Booking, emails map[accounts.AccountID]accounts.Email) ExportRow {
	return ExportRow{
		BookingID:   booking.ID,
		RoomName:    booking.RoomName,
		Slot:        booking.Slot,
		Email:       emails[booking.AccountID],
		Status:      booking.Status,
		CreatedAt:   booking.CreatedAt,
		CancelledAt: booking.CancelledAt,
	}
}

func exportDays(from, to Date) ([]Date, error) {
	first := utcMidnight(from)
	last := utcMidnight(to)
	if last.Before(first) {
		return nil, &InvalidInputError{Problems: []FieldProblem{{Field: "to", Reason: "must not be before from"}}}
	}
	count := int(last.Sub(first).Hours()/hoursInDay) + 1
	if count > maxExportDays {
		return nil, ErrExportRangeTooLong
	}
	days := make([]Date, 0, count)
	for day := first; !day.After(last); day = day.AddDate(0, 0, 1) {
		days = append(days, dateOfUTC(day))
	}
	return days, nil
}

func utcMidnight(date Date) time.Time {
	return time.Date(date.Year, date.Month, date.Day, 0, 0, 0, 0, time.UTC)
}

func dateOfUTC(at time.Time) Date {
	return Date{Year: at.Year(), Month: at.Month(), Day: at.Day()}
}
