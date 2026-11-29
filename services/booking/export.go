package booking

import (
	"context"
	"fmt"
	"time"

	"roombooking/services/accounts"
)

const maxExportDays = 366

const (
	exportToBeforeFromReason = "must not be before from"
	exportTooLongReason      = "must be at most %d days after from"
)

type ExportFilter struct {
	From, To LocalDate
	RoomID   RoomID
}

type ExportRequest struct {
	Filter ExportFilter
	Emit   func(ExportRow) error
}

type ExportWindow struct {
	From, To time.Time
	RoomID   RoomID
}

type ExportRow struct {
	BookingID   BookingID
	UserID      accounts.UserID
	RoomName    string
	Slot        Slot
	Email       accounts.Email
	Status      BookingStatus
	CreatedAt   time.Time
	CancelledAt time.Time
}

func (s *Service) ExportBookings(ctx context.Context, caller accounts.Caller, request ExportRequest) error {
	if err := requireAdmin(caller); err != nil {
		return err
	}
	if err := checkExportRange(request.Filter.From, request.Filter.To); err != nil {
		return err
	}
	if request.Filter.RoomID != 0 {
		if err := s.store.CheckRoomExists(ctx, request.Filter.RoomID); err != nil {
			return err
		}
	}
	window := ExportWindow{
		From:   startOfLocalDay(request.Filter.From, s.location),
		To:     startOfLocalDay(nextLocalDay(request.Filter.To), s.location),
		RoomID: request.Filter.RoomID,
	}
	return s.store.EachBookingForExport(ctx, window, func(batch []ExportRow) error {
		return s.emitWithEmails(ctx, batch, request.Emit)
	})
}

func (s *Service) emitWithEmails(ctx context.Context, batch []ExportRow, emit func(ExportRow) error) error {
	ids := make([]accounts.UserID, 0, len(batch))
	for _, row := range batch {
		ids = append(ids, row.UserID)
	}
	emails, err := s.emails.EmailsOf(ctx, ids)
	if err != nil {
		return err
	}
	for _, row := range batch {
		email, found := emails[row.UserID]
		if !found {
			return fmt.Errorf("no account for export row %d", int64(row.BookingID))
		}
		row.Email = email
		if err := emit(row); err != nil {
			return err
		}
	}
	return nil
}

func checkExportRange(from, to LocalDate) error {
	fromDay := utcDay(from)
	toDay := utcDay(to)
	if toDay.Before(fromDay) {
		return exportRangeError(exportToBeforeFromReason)
	}
	if toDay.Sub(fromDay) > maxExportDays*24*time.Hour {
		return exportRangeError(fmt.Sprintf(exportTooLongReason, maxExportDays))
	}
	return nil
}

func exportRangeError(reason string) error {
	return &ValidationError{Fields: []FieldError{{Field: "to", Reason: reason}}}
}

func utcDay(date LocalDate) time.Time {
	return time.Date(date.Year, date.Month, date.Day, 0, 0, 0, 0, time.UTC)
}

func nextLocalDay(date LocalDate) LocalDate {
	next := time.Date(date.Year, date.Month, date.Day+1, 0, 0, 0, 0, time.UTC)
	return localDateOf(next)
}

func startOfLocalDay(date LocalDate, location *time.Location) time.Time {
	return time.Date(date.Year, date.Month, date.Day, 0, 0, 0, 0, location)
}
