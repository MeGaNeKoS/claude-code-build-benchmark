package bookingrepo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

const (
	exportPageSize  = 500
	roomExistsQuery = `SELECT EXISTS (SELECT 1 FROM rooms WHERE id = ?)`
	exportPageQuery = `SELECT b.id, b.user_id, r.name, b.slot_start, b.status, b.created_at, b.cancelled_at FROM bookings AS b JOIN rooms AS r ON r.id = b.room_id WHERE b.slot_start < ? AND (? = 0 OR b.room_id = ?) AND (b.slot_start, b.id) > (?, ?) ORDER BY b.slot_start, b.id LIMIT ?`
)

type exportCursor struct {
	slotStart int64
	bookingID int64
}

func (s *Store) CheckRoomExists(ctx context.Context, id booking.RoomID) error {
	var exists bool
	if err := s.db.QueryRowContext(ctx, roomExistsQuery, int64(id)).Scan(&exists); err != nil {
		return fmt.Errorf("check room exists: %w", err)
	}
	if !exists {
		return booking.ErrRoomNotFound
	}
	return nil
}

func (s *Store) EachBookingForExport(ctx context.Context, window booking.ExportWindow, each func([]booking.ExportRow) error) error {
	cursor := exportCursor{slotStart: window.From.Unix()}
	for {
		page, err := s.exportPage(ctx, window, cursor)
		if err != nil {
			return err
		}
		if len(page) == 0 {
			return nil
		}
		if err := each(page); err != nil {
			return err
		}
		last := page[len(page)-1]
		cursor = exportCursor{slotStart: last.Slot.UnixStart(), bookingID: int64(last.BookingID)}
		if len(page) < exportPageSize {
			return nil
		}
	}
}

func (s *Store) exportPage(ctx context.Context, window booking.ExportWindow, cursor exportCursor) (page []booking.ExportRow, err error) {
	rows, err := s.db.QueryContext(ctx, exportPageQuery,
		window.To.Unix(),
		int64(window.RoomID), int64(window.RoomID),
		cursor.slotStart, cursor.bookingID,
		exportPageSize,
	)
	if err != nil {
		return nil, fmt.Errorf("query export page: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		row, err := scanExportRow(rows)
		if err != nil {
			return nil, err
		}
		page = append(page, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read export page: %w", err)
	}
	return page, nil
}

func scanExportRow(row rowScanner) (booking.ExportRow, error) {
	var bookingID, userID, slotStart, createdAt int64
	var roomName, status string
	var cancelledAt sql.NullInt64
	if err := row.Scan(&bookingID, &userID, &roomName, &slotStart, &status, &createdAt, &cancelledAt); err != nil {
		return booking.ExportRow{}, fmt.Errorf("scan export row: %w", err)
	}
	exported := booking.ExportRow{
		BookingID: booking.BookingID(bookingID),
		UserID:    accounts.UserID(userID),
		RoomName:  roomName,
		Slot:      booking.SlotAt(slotStart),
		Status:    booking.BookingStatus(status),
		CreatedAt: time.Unix(createdAt, 0).UTC(),
	}
	if cancelledAt.Valid {
		exported.CancelledAt = time.Unix(cancelledAt.Int64, 0).UTC()
	}
	return exported, nil
}
