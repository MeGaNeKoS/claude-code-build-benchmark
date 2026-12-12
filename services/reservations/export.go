package reservations

import (
	"context"
	"time"

	"room-booking/services/accounts"
)

type ExportFilter struct {
	from   Date
	to     Date
	roomID *RoomID
}

type ExportWindow struct {
	From   time.Time
	Until  time.Time
	RoomID *RoomID
}

type ExportBooking struct {
	Booking
	RoomName string
	Email    accounts.Email
}

func NewExportFilter(from, to string, roomID *RoomID) (ExportFilter, error) {
	first, err := parseDate("from", from)
	if err != nil {
		return ExportFilter{}, err
	}
	last, err := parseDate("to", to)
	if err != nil {
		return ExportFilter{}, err
	}
	if last.wall.Before(first.wall) {
		return ExportFilter{}, invalidField("to", "date_order", "Set the end date on or after the start date.")
	}
	return ExportFilter{from: first, to: last, roomID: roomID}, nil
}

func (s *Service) Export(ctx context.Context, actor accounts.Actor, filter ExportFilter, emit func(ExportBooking) error) error {
	if err := requireAdmin(actor); err != nil {
		return err
	}
	from, _ := scanBounds(filter.from)
	_, until := scanBounds(filter.to)
	window := ExportWindow{From: from, Until: until, RoomID: filter.roomID}
	return s.store.StreamExport(ctx, window, func(row ExportBooking) error {
		row.Booking = s.localBooking(row.Booking)
		date := dateOf(row.Start).wall
		if date.Before(filter.from.wall) || date.After(filter.to.wall) {
			return nil
		}
		row.CreatedAt = row.CreatedAt.In(s.zone)
		if row.CancelledAt != nil {
			cancelled := row.CancelledAt.In(s.zone)
			row.CancelledAt = &cancelled
		}
		return emit(row)
	})
}
