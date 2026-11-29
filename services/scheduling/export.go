package scheduling

import (
	"context"
	"fmt"
	"time"

	accountsservice "roombooking/services/accounts"
)

const maxExportRangeDays = 366

type ExportRequest struct {
	From   LocalDate
	To     LocalDate
	RoomID *RoomID
}

type ExportRow struct {
	Booking  Booking
	RoomName RoomName
	Email    accountsservice.Email
}

func (s *Service) ExportBookings(ctx context.Context, request ExportRequest) ([]ExportRow, error) {
	if err := checkExportRange(request.From, request.To); err != nil {
		return nil, err
	}
	from, _ := s.grid.DayBounds(request.From)
	_, to := s.grid.DayBounds(request.To)
	var bookings []BookingWithRoom
	err := s.store.InTransaction(ctx, func(tx Tx) error {
		if err := checkExportRoom(ctx, tx, request.RoomID); err != nil {
			return err
		}
		listed, err := tx.BookingsForExport(ctx, from, to, request.RoomID)
		if err != nil {
			return err
		}
		bookings = listed
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.exportRowsWithEmails(ctx, bookings)
}

func checkExportRange(from, to LocalDate) error {
	first := utcDay(from)
	last := utcDay(to)
	if last.Before(first) || last.After(first.AddDate(0, 0, maxExportRangeDays)) {
		return ErrInvalidDateRange
	}
	return nil
}

func utcDay(date LocalDate) time.Time {
	return time.Date(date.Year, date.Month, date.Day, 0, 0, 0, 0, time.UTC)
}

func checkExportRoom(ctx context.Context, tx Tx, room *RoomID) error {
	if room == nil {
		return nil
	}
	exists, err := tx.RoomExists(ctx, *room)
	if err != nil {
		return err
	}
	if !exists {
		return ErrRoomNotFound
	}
	return nil
}

func (s *Service) exportRowsWithEmails(ctx context.Context, bookings []BookingWithRoom) ([]ExportRow, error) {
	if len(bookings) == 0 {
		return []ExportRow{}, nil
	}
	plain := make([]Booking, len(bookings))
	for i, listed := range bookings {
		plain[i] = listed.Booking
	}
	emails, err := s.directory.EmailsByID(ctx, bookerIDs(plain))
	if err != nil {
		return nil, fmt.Errorf("look up export booker emails: %w", err)
	}
	rows := make([]ExportRow, 0, len(bookings))
	for _, listed := range bookings {
		email, known := emails[listed.Booking.AccountID]
		if !known {
			return nil, fmt.Errorf("no email for account %d holding booking %d", listed.Booking.AccountID, listed.Booking.ID)
		}
		rows = append(rows, ExportRow{Booking: listed.Booking, RoomName: listed.RoomName, Email: email})
	}
	return rows, nil
}
