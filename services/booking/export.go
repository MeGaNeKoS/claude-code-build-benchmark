package booking

import (
	"context"
	"iter"
	"time"

	"roombooking/services/accounts"
)

const exportPageSize = 500

type ExportQuery struct {
	From, To *LocalDate
	Room     *RoomID
}

type ExportRow struct {
	Booking  Booking
	RoomName string
	Email    accounts.Email
}

type ExportCursor struct {
	Start     time.Time
	RoomName  string
	CreatedAt time.Time
	ID        BookingID
}

type ExportPage struct {
	From, To time.Time
	Room     *RoomID
	After    *ExportCursor
	Limit    int
}

func (s *Service) ExportBookings(ctx context.Context, query ExportQuery) (iter.Seq2[ExportRow, error], error) {
	first, last, err := exportRange(query.From, query.To)
	if err != nil {
		return nil, err
	}
	if err := s.checkExportRoom(ctx, query.Room); err != nil {
		return nil, err
	}
	page := ExportPage{From: first.startIn(s.location), To: last.addDays(1).startIn(s.location), Room: query.Room, Limit: exportPageSize}
	return s.exportRows(ctx, page), nil
}

func exportRange(from, to *LocalDate) (LocalDate, LocalDate, error) {
	var problems []FieldProblem
	if from == nil {
		problems = append(problems, FieldProblem{Field: fieldFrom, Code: codeRequired})
	}
	if to == nil {
		problems = append(problems, FieldProblem{Field: fieldTo, Code: codeRequired})
	}
	if len(problems) > 0 {
		return LocalDate{}, LocalDate{}, &ValidationError{Fields: problems}
	}
	if err := checkRange(*from, *to); err != nil {
		return LocalDate{}, LocalDate{}, err
	}
	return *from, *to, nil
}

func (s *Service) checkExportRoom(ctx context.Context, room *RoomID) error {
	if room == nil {
		return nil
	}
	_, err := s.store.RoomInHistory(ctx, *room)
	return err
}

func (s *Service) exportRows(ctx context.Context, page ExportPage) iter.Seq2[ExportRow, error] {
	return func(yield func(ExportRow, error) bool) {
		current := page
		for {
			listings, err := s.store.ExportPage(ctx, current)
			if err != nil {
				yield(ExportRow{}, err)
				return
			}
			rows, err := s.withExportEmails(ctx, listings)
			if err != nil {
				yield(ExportRow{}, err)
				return
			}
			for _, row := range rows {
				if !yield(row, nil) {
					return
				}
			}
			if len(listings) < current.Limit {
				return
			}
			cursor := cursorAfter(listings[len(listings)-1])
			current.After = &cursor
		}
	}
}

func (s *Service) withExportEmails(ctx context.Context, listings []BookingListing) ([]ExportRow, error) {
	bookings := make([]Booking, 0, len(listings))
	for _, listing := range listings {
		bookings = append(bookings, listing.Booking)
	}
	emails, err := s.emails.EmailsByID(ctx, distinctAccounts(bookings))
	if err != nil {
		return nil, err
	}
	rows := make([]ExportRow, 0, len(listings))
	for _, listing := range listings {
		email, err := bookingEmail(listing.Booking, emails)
		if err != nil {
			return nil, err
		}
		rows = append(rows, ExportRow{Booking: listing.Booking, RoomName: listing.RoomName, Email: email})
	}
	return rows, nil
}

func cursorAfter(listing BookingListing) ExportCursor {
	return ExportCursor{
		Start:     listing.Booking.Start,
		RoomName:  listing.RoomName,
		CreatedAt: listing.Booking.CreatedAt,
		ID:        listing.Booking.ID,
	}
}
