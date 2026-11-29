package scheduling

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	accountsservice "roombooking/services/accounts"
	schedulingservice "roombooking/services/scheduling"
)

const slotOccupancySQL = `SELECT
	(SELECT COUNT(*) FROM bookings WHERE room_id = ? AND slot_start = ? AND status = ?),
	EXISTS (SELECT 1 FROM bookings WHERE account_id = ? AND slot_start = ? AND status = ?)`

const insertBookingSQL = `INSERT INTO bookings (room_id, account_id, slot_start, status, created_at)
VALUES (?, ?, ?, ?, ?)
RETURNING id`

const confirmedBookingsBetweenSQL = `SELECT id, room_id, account_id, slot_start, created_at FROM bookings
WHERE room_id = ? AND status = ? AND slot_start >= ? AND slot_start < ?
ORDER BY slot_start, id`

const unstartedConfirmedBookingsOfRoomSQL = `SELECT id, room_id, account_id, slot_start, created_at FROM bookings
WHERE room_id = ? AND status = ? AND slot_start > ?
ORDER BY slot_start, id`

const bookingsForExportSQL = `SELECT b.id, b.room_id, b.account_id, b.slot_start, b.status, b.created_at, b.cancelled_at, r.name
FROM bookings b
JOIN rooms r ON r.id = b.room_id
WHERE b.slot_start >= ? AND b.slot_start < ? AND (? IS NULL OR b.room_id = ?)
ORDER BY b.slot_start, b.id`

const confirmedBookingsOfAccountSQL = `SELECT b.id, b.room_id, b.account_id, b.slot_start, b.created_at, r.name
FROM bookings b
JOIN rooms r ON r.id = b.room_id
WHERE b.account_id = ? AND b.status = ? AND b.slot_start > ?
ORDER BY b.slot_start, b.id`

const findBookingSQL = `SELECT id, room_id, account_id, slot_start, status, created_at, cancelled_at
FROM bookings WHERE id = ?`

const saveCancellationSQL = `UPDATE bookings SET status = ?, cancelled_at = ?
WHERE id = ? AND status = ?`

func (t *transaction) FindBooking(ctx context.Context, id schedulingservice.BookingID) (schedulingservice.Booking, error) {
	booking, err := scanBookingRecord(t.tx.QueryRowContext(ctx, findBookingSQL, int64(id)))
	if errors.Is(err, sql.ErrNoRows) {
		return schedulingservice.Booking{}, schedulingservice.ErrBookingNotFound
	}
	if err != nil {
		return schedulingservice.Booking{}, fmt.Errorf("find booking: %w", err)
	}
	return booking, nil
}

const moveBookingSQL = `UPDATE bookings SET room_id = ?, slot_start = ?
WHERE id = ? AND status = ?
RETURNING id, room_id, account_id, slot_start, status, created_at, cancelled_at`

func (t *transaction) MoveBooking(ctx context.Context, id schedulingservice.BookingID, room schedulingservice.RoomID, slot schedulingservice.SlotStart) (schedulingservice.Booking, error) {
	booking, err := scanBookingRecord(t.tx.QueryRowContext(ctx, moveBookingSQL,
		int64(room),
		slot.Time().Unix(),
		int64(id),
		string(schedulingservice.BookingConfirmed),
	))
	if isUniqueViolation(err) {
		return schedulingservice.Booking{}, schedulingservice.ErrAlreadyBookedThisHour
	}
	if errors.Is(err, sql.ErrNoRows) {
		return schedulingservice.Booking{}, schedulingservice.ErrBookingNotFound
	}
	if err != nil {
		return schedulingservice.Booking{}, fmt.Errorf("move booking: %w", err)
	}
	return booking, nil
}

func (t *transaction) SaveCancellation(ctx context.Context, booking schedulingservice.Booking) error {
	result, err := t.tx.ExecContext(ctx, saveCancellationSQL,
		string(schedulingservice.BookingCancelled),
		booking.CancelledAt.UTC().Unix(),
		int64(booking.ID),
		string(schedulingservice.BookingConfirmed),
	)
	if err != nil {
		return fmt.Errorf("save cancellation: %w", err)
	}
	rowsChanged, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count cancelled bookings: %w", err)
	}
	if rowsChanged != 1 {
		return fmt.Errorf("save cancellation of booking %d changed %d rows, want 1", booking.ID, rowsChanged)
	}
	return nil
}

func (t *transaction) SlotOccupancy(ctx context.Context, room schedulingservice.RoomID, slot schedulingservice.SlotStart, caller accountsservice.AccountID) (schedulingservice.SlotOccupancy, error) {
	slotUnix := slot.Time().Unix()
	confirmed := string(schedulingservice.BookingConfirmed)
	var seats, callerBooked int64
	err := t.tx.QueryRowContext(ctx, slotOccupancySQL,
		int64(room), slotUnix, confirmed,
		int64(caller), slotUnix, confirmed,
	).Scan(&seats, &callerBooked)
	if err != nil {
		return schedulingservice.SlotOccupancy{}, fmt.Errorf("count slot bookings: %w", err)
	}
	return schedulingservice.SlotOccupancy{
		ConfirmedSeats:       int(seats),
		CallerBookedThisHour: callerBooked == 1,
	}, nil
}

func (t *transaction) InsertBooking(ctx context.Context, booking schedulingservice.NewBooking) (schedulingservice.Booking, error) {
	var id int64
	err := t.tx.QueryRowContext(ctx, insertBookingSQL,
		int64(booking.RoomID),
		int64(booking.AccountID),
		booking.SlotStart.Time().Unix(),
		string(schedulingservice.BookingConfirmed),
		booking.CreatedAt.UTC().Unix(),
	).Scan(&id)
	if isUniqueViolation(err) {
		return schedulingservice.Booking{}, schedulingservice.ErrAlreadyBookedThisHour
	}
	if err != nil {
		return schedulingservice.Booking{}, fmt.Errorf("insert booking: %w", err)
	}
	return schedulingservice.Booking{
		ID:        schedulingservice.BookingID(id),
		RoomID:    booking.RoomID,
		AccountID: booking.AccountID,
		SlotStart: booking.SlotStart,
		Status:    schedulingservice.BookingConfirmed,
		CreatedAt: booking.CreatedAt.UTC(),
	}, nil
}

func (t *transaction) ConfirmedBookingsBetween(ctx context.Context, room schedulingservice.RoomID, from, to time.Time) ([]schedulingservice.Booking, error) {
	return t.queryBookings(ctx, confirmedBookingsBetweenSQL,
		int64(room),
		string(schedulingservice.BookingConfirmed),
		from.UTC().Unix(),
		to.UTC().Unix(),
	)
}

func (t *transaction) UnstartedConfirmedBookingsOfRoom(ctx context.Context, room schedulingservice.RoomID, now time.Time) ([]schedulingservice.Booking, error) {
	return t.queryBookings(ctx, unstartedConfirmedBookingsOfRoomSQL,
		int64(room),
		string(schedulingservice.BookingConfirmed),
		now.UTC().Unix(),
	)
}

func (t *transaction) BookingsForExport(ctx context.Context, from, to time.Time, room *schedulingservice.RoomID) (bookings []schedulingservice.BookingWithRoom, err error) {
	roomFilter := sql.NullInt64{}
	if room != nil {
		roomFilter = sql.NullInt64{Int64: int64(*room), Valid: true}
	}
	rows, err := t.tx.QueryContext(ctx, bookingsForExportSQL,
		from.UTC().Unix(),
		to.UTC().Unix(),
		roomFilter,
		roomFilter,
	)
	if err != nil {
		return nil, fmt.Errorf("list bookings for export: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()

	for rows.Next() {
		listed, err := scanExportBooking(rows)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, listed)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read bookings for export: %w", err)
	}
	return bookings, nil
}

func (t *transaction) queryBookings(ctx context.Context, query string, args ...any) (bookings []schedulingservice.Booking, err error) {
	rows, err := t.tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list bookings: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()

	for rows.Next() {
		booking, err := scanBooking(rows)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, booking)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read bookings: %w", err)
	}
	return bookings, nil
}

func (t *transaction) ConfirmedBookingsOfAccount(ctx context.Context, account accountsservice.AccountID, slotStartAfter time.Time) (bookings []schedulingservice.BookingWithRoom, err error) {
	rows, err := t.tx.QueryContext(ctx, confirmedBookingsOfAccountSQL,
		int64(account),
		string(schedulingservice.BookingConfirmed),
		slotStartAfter.UTC().Unix(),
	)
	if err != nil {
		return nil, fmt.Errorf("list account bookings: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()

	for rows.Next() {
		booking, err := scanBookingWithRoom(rows)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, booking)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read account bookings: %w", err)
	}
	return bookings, nil
}

func scanBookingWithRoom(scanner rowScanner) (schedulingservice.BookingWithRoom, error) {
	var id, roomID, accountID, slotStart, createdAt int64
	var roomName string
	if err := scanner.Scan(&id, &roomID, &accountID, &slotStart, &createdAt, &roomName); err != nil {
		return schedulingservice.BookingWithRoom{}, fmt.Errorf("scan account booking: %w", err)
	}
	return schedulingservice.BookingWithRoom{
		Booking:  storedBooking(id, roomID, accountID, slotStart, createdAt),
		RoomName: schedulingservice.RoomName(roomName),
	}, nil
}

func scanBooking(scanner rowScanner) (schedulingservice.Booking, error) {
	var id, roomID, accountID, slotStart, createdAt int64
	if err := scanner.Scan(&id, &roomID, &accountID, &slotStart, &createdAt); err != nil {
		return schedulingservice.Booking{}, fmt.Errorf("scan booking: %w", err)
	}
	return storedBooking(id, roomID, accountID, slotStart, createdAt), nil
}

func scanBookingRecord(scanner rowScanner) (schedulingservice.Booking, error) {
	var id, roomID, accountID, slotStart, createdAt int64
	var status string
	var cancelledAt sql.NullInt64
	if err := scanner.Scan(&id, &roomID, &accountID, &slotStart, &status, &createdAt, &cancelledAt); err != nil {
		return schedulingservice.Booking{}, err
	}
	return bookingRecordFrom(id, roomID, accountID, slotStart, createdAt, status, cancelledAt), nil
}

func scanExportBooking(scanner rowScanner) (schedulingservice.BookingWithRoom, error) {
	var id, roomID, accountID, slotStart, createdAt int64
	var status, roomName string
	var cancelledAt sql.NullInt64
	if err := scanner.Scan(&id, &roomID, &accountID, &slotStart, &status, &createdAt, &cancelledAt, &roomName); err != nil {
		return schedulingservice.BookingWithRoom{}, fmt.Errorf("scan export booking: %w", err)
	}
	return schedulingservice.BookingWithRoom{
		Booking:  bookingRecordFrom(id, roomID, accountID, slotStart, createdAt, status, cancelledAt),
		RoomName: schedulingservice.RoomName(roomName),
	}, nil
}

func bookingRecordFrom(id, roomID, accountID, slotStart, createdAt int64, status string, cancelledAt sql.NullInt64) schedulingservice.Booking {
	booking := storedBooking(id, roomID, accountID, slotStart, createdAt)
	booking.Status = schedulingservice.BookingStatus(status)
	if cancelledAt.Valid {
		booking.CancelledAt = time.Unix(cancelledAt.Int64, 0).UTC()
	}
	return booking
}

func storedBooking(id, roomID, accountID, slotStart, createdAt int64) schedulingservice.Booking {
	return schedulingservice.Booking{
		ID:        schedulingservice.BookingID(id),
		RoomID:    schedulingservice.RoomID(roomID),
		AccountID: accountsservice.AccountID(accountID),
		SlotStart: schedulingservice.SlotStartFromStored(time.Unix(slotStart, 0)),
		Status:    schedulingservice.BookingConfirmed,
		CreatedAt: time.Unix(createdAt, 0).UTC(),
	}
}
