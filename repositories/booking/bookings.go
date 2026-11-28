package booking

import (
	"context"
	"database/sql"
	"time"

	"roombooking/infrastructure/sqlite"
	"roombooking/services/accounts"
	"roombooking/services/booking"
)

const (
	bookingColumns = `id, room_id, account_id, start_at, state, created_at, cancelled_at`

	insertBookingQuery = `INSERT INTO bookings (` + bookingColumns + `) VALUES (?, ?, ?, ?, ?, ?, ?)`

	confirmedInRoomAtStartQuery = `SELECT COUNT(*) FROM bookings WHERE room_id = ? AND start_at = ? AND state = 'confirmed'`

	accountHoldsStartQuery = `SELECT COUNT(*) FROM bookings WHERE account_id = ? AND start_at = ? AND state = 'confirmed' AND id <> ?`

	confirmedInRoomBetweenQuery = `SELECT ` + bookingColumns + ` FROM bookings
		WHERE room_id = ? AND state = 'confirmed' AND start_at >= ? AND start_at < ?
		ORDER BY start_at, created_at`

	bookingListingsQuery = `SELECT b.id, b.room_id, b.account_id, b.start_at, b.state, b.created_at, b.cancelled_at, r.name
		FROM bookings b JOIN rooms r ON r.id = b.room_id
		WHERE b.account_id = ? AND b.start_at >= ? AND b.start_at < ?
		ORDER BY b.start_at, b.created_at`
)

func (s *Store) Book(ctx context.Context, write booking.BookingWrite) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return storeError(err)
	}
	defer rollbackUnlessCommitted(tx, &err)
	view, err := loadSlotView(ctx, tx, write.Booking)
	if err != nil {
		return err
	}
	dropped, err := write.Decide(view)
	if err != nil {
		return err
	}
	if err = insertBooking(ctx, tx, write.Booking); err != nil {
		return err
	}
	if err = endEntries(ctx, tx, dropped); err != nil {
		return err
	}
	return storeError(tx.Commit())
}

func (s *Store) ConfirmedBookingsInRoom(ctx context.Context, roomID booking.RoomID, from, to time.Time) ([]booking.Booking, error) {
	rows, err := s.db.QueryContext(ctx, confirmedInRoomBetweenQuery, string(roomID), from.Unix(), to.Unix())
	if err != nil {
		return nil, storeError(err)
	}
	return collectRows(rows, scanBooking)
}

func (s *Store) BookingsOf(ctx context.Context, account accounts.AccountID, from, to time.Time) ([]booking.BookingListing, error) {
	rows, err := s.db.QueryContext(ctx, bookingListingsQuery, string(account), from.Unix(), to.Unix())
	if err != nil {
		return nil, storeError(err)
	}
	return collectRows(rows, scanBookingListing)
}

func loadSlotView(ctx context.Context, tx *sql.Tx, b booking.Booking) (booking.SlotView, error) {
	room, err := liveRoomByID(ctx, tx, b.RoomID)
	if err != nil {
		return booking.SlotView{}, err
	}
	confirmed, err := countRows(ctx, tx, confirmedInRoomAtStartQuery, string(b.RoomID), b.Start.Unix())
	if err != nil {
		return booking.SlotView{}, err
	}
	holding, err := countRows(ctx, tx, accountHoldsStartQuery, string(b.Account), b.Start.Unix(), string(b.ID))
	if err != nil {
		return booking.SlotView{}, err
	}
	holderWaiting, err := holderWaitingEntries(ctx, tx, b.Account, b.Start)
	if err != nil {
		return booking.SlotView{}, err
	}
	return booking.SlotView{Room: room, Confirmed: confirmed, HolderHasHour: holding > 0, HolderWaiting: holderWaiting}, nil
}

func countRows(ctx context.Context, querier rowQuerier, query string, args ...any) (int, error) {
	var count int
	if err := querier.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
		return 0, storeError(err)
	}
	return count, nil
}

func insertBooking(ctx context.Context, tx *sql.Tx, b booking.Booking) error {
	_, err := tx.ExecContext(ctx, insertBookingQuery,
		string(b.ID), string(b.RoomID), string(b.Account), b.Start.Unix(), string(b.State),
		b.CreatedAt.Unix(), nullableSeconds(b.CancelledAt))
	return bookingWriteError(err)
}

func bookingWriteError(err error) error {
	if sqlite.IsUniqueViolation(err) {
		return booking.ErrAlreadyBookedThisHour
	}
	return storeError(err)
}

func nullableSeconds(instant time.Time) sql.NullInt64 {
	if instant.IsZero() {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: instant.Unix(), Valid: true}
}

type bookingRow struct {
	id, roomID, accountID, state string
	startSeconds, createdSeconds int64
	cancelledSeconds             sql.NullInt64
	roomName                     string
}

func (row *bookingRow) bookingDestinations() []any {
	return []any{&row.id, &row.roomID, &row.accountID, &row.startSeconds, &row.state, &row.createdSeconds, &row.cancelledSeconds}
}

func (row bookingRow) booking() booking.Booking {
	return booking.Booking{
		ID:          booking.BookingID(row.id),
		Account:     accounts.AccountID(row.accountID),
		RoomID:      booking.RoomID(row.roomID),
		Start:       time.Unix(row.startSeconds, 0).UTC(),
		State:       booking.State(row.state),
		CreatedAt:   time.Unix(row.createdSeconds, 0).UTC(),
		CancelledAt: nullableInstant(row.cancelledSeconds),
	}
}

func nullableInstant(seconds sql.NullInt64) time.Time {
	if !seconds.Valid {
		return time.Time{}
	}
	return time.Unix(seconds.Int64, 0).UTC()
}

func scanBooking(scanner rowScanner) (booking.Booking, error) {
	var row bookingRow
	if err := scanner.Scan(row.bookingDestinations()...); err != nil {
		return booking.Booking{}, err
	}
	return row.booking(), nil
}

func scanBookingListing(scanner rowScanner) (booking.BookingListing, error) {
	var row bookingRow
	if err := scanner.Scan(append(row.bookingDestinations(), &row.roomName)...); err != nil {
		return booking.BookingListing{}, err
	}
	return booking.BookingListing{Booking: row.booking(), RoomName: row.roomName}, nil
}
