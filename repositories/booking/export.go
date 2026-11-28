package booking

import (
	"context"

	"roombooking/services/booking"
)

const (
	exportListingsQuery = `SELECT b.id, b.room_id, b.account_id, b.start_at, b.state, b.created_at, b.cancelled_at, r.name
		FROM bookings b JOIN rooms r ON r.id = b.room_id
		WHERE b.start_at >= ? AND b.start_at < ?`

	exportRoomQuery = ` AND b.room_id = ?`

	exportAfterCursorQuery = ` AND (b.start_at, r.name, b.created_at, b.id) > (?, ?, ?, ?)`

	exportOrderQuery = ` ORDER BY b.start_at, r.name, b.created_at, b.id LIMIT ?`
)

func (s *Store) ExportPage(ctx context.Context, page booking.ExportPage) ([]booking.BookingListing, error) {
	query, args := exportPageQuery(page)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, storeError(err)
	}
	return collectRows(rows, scanBookingListing)
}

func exportPageQuery(page booking.ExportPage) (string, []any) {
	query := exportListingsQuery
	args := []any{page.From.Unix(), page.To.Unix()}
	if page.Room != nil {
		query += exportRoomQuery
		args = append(args, string(*page.Room))
	}
	if page.After != nil {
		query += exportAfterCursorQuery
		args = append(args, page.After.Start.Unix(), page.After.RoomName, page.After.CreatedAt.Unix(), string(page.After.ID))
	}
	query += exportOrderQuery
	args = append(args, page.Limit)
	return query, args
}

func (s *Store) RoomInHistory(ctx context.Context, id booking.RoomID) (booking.Room, error) {
	return roomWhere(ctx, s.db, roomsQuery+` WHERE id = ?`, id)
}
