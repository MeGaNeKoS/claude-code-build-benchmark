package scheduling

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/scheduling"
)

const confirmedBookingsBetweenSQL = `SELECT slot_start, account_id FROM bookings
WHERE room_id = ? AND status = 'confirmed' AND slot_start >= ? AND slot_start < ?
ORDER BY created_at, id`

const bookingsOfAccountSQL = `SELECT bookings.id, bookings.room_id, rooms.name, bookings.slot_start, bookings.created_at
FROM bookings
JOIN rooms ON rooms.id = bookings.room_id
WHERE bookings.account_id = ? AND bookings.status = 'confirmed' AND bookings.slot_start > ?
ORDER BY bookings.slot_start, bookings.id`

const insertBookingSQL = `INSERT INTO bookings (room_id, account_id, slot_start, status, created_at, cancelled_at)
VALUES (?, ?, ?, 'confirmed', ?, NULL)
ON CONFLICT DO NOTHING
RETURNING id`

const countConfirmedSQL = `SELECT COUNT(*) FROM bookings
WHERE room_id = ? AND slot_start = ? AND status = 'confirmed'`

const holdsBookingSQL = `SELECT EXISTS (
SELECT 1 FROM bookings
WHERE account_id = ? AND slot_start = ? AND status = 'confirmed')`

const findBookingSQL = `SELECT bookings.id, bookings.room_id, rooms.name, bookings.account_id, bookings.slot_start,
bookings.status, bookings.created_at, bookings.cancelled_at
FROM bookings
JOIN rooms ON rooms.id = bookings.room_id
WHERE bookings.id = ?`

const saveCancellationSQL = `UPDATE bookings SET status = 'cancelled', cancelled_at = ?
WHERE id = ? AND status = 'confirmed'`

const saveMoveSQL = `UPDATE bookings SET room_id = ?, slot_start = ?
WHERE id = ? AND status = 'confirmed'
AND NOT EXISTS (
SELECT 1 FROM bookings AS other
WHERE other.account_id = bookings.account_id AND other.slot_start = ?
AND other.status = 'confirmed' AND other.id <> bookings.id)`

type writeTx struct {
	tx *sql.Tx
}

func (s *Store) InWriteTx(ctx context.Context, work func(tx scheduling.WriteTx) error) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer rollbackOnExit(tx, &err)
	if err = work(writeTx{tx: tx}); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) ConfirmedBookingsBetween(ctx context.Context, room scheduling.RoomID, start, end time.Time) (bookings []scheduling.DayBooking, err error) {
	rows, err := s.db.QueryContext(ctx, confirmedBookingsBetweenSQL, int64(room), start.Unix(), end.Unix())
	if err != nil {
		return nil, err
	}
	defer closeRows(rows, &err)
	bookings = []scheduling.DayBooking{}
	for rows.Next() {
		var slotStart, accountID int64
		if err = rows.Scan(&slotStart, &accountID); err != nil {
			return nil, err
		}
		bookings = append(bookings, scheduling.DayBooking{
			Slot:      scheduling.StoredSlotStart(time.Unix(slotStart, 0)),
			AccountID: accounts.AccountID(accountID),
		})
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return bookings, nil
}

const bookingsBetweenSQL = `SELECT bookings.id, bookings.room_id, rooms.name, bookings.account_id, bookings.slot_start,
bookings.status, bookings.created_at, bookings.cancelled_at
FROM bookings
JOIN rooms ON rooms.id = bookings.room_id
WHERE bookings.slot_start >= ? AND bookings.slot_start < ?
AND (? IS NULL OR bookings.room_id = ?)
ORDER BY bookings.slot_start, rooms.name_key, bookings.created_at, bookings.id`

func (s *Store) BookingsBetween(ctx context.Context, room *scheduling.RoomID, start, end time.Time) (bookings []scheduling.Booking, err error) {
	roomFilter := optionalRoomID(room)
	rows, err := s.db.QueryContext(ctx, bookingsBetweenSQL, start.Unix(), end.Unix(), roomFilter, roomFilter)
	if err != nil {
		return nil, err
	}
	defer closeRows(rows, &err)
	bookings = []scheduling.Booking{}
	for rows.Next() {
		booking, scanErr := scanBooking(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		bookings = append(bookings, booking)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return bookings, nil
}

func optionalRoomID(room *scheduling.RoomID) sql.NullInt64 {
	if room == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(*room), Valid: true}
}

func (s *Store) BookingsOfAccountStartingAfter(ctx context.Context, account accounts.AccountID, startsAfter time.Time) (bookings []scheduling.Booking, err error) {
	rows, err := s.db.QueryContext(ctx, bookingsOfAccountSQL, int64(account), startsAfter.Unix())
	if err != nil {
		return nil, err
	}
	defer closeRows(rows, &err)
	bookings = []scheduling.Booking{}
	for rows.Next() {
		booking, scanErr := scanAccountBooking(rows, account)
		if scanErr != nil {
			return nil, scanErr
		}
		bookings = append(bookings, booking)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return bookings, nil
}

func scanAccountBooking(rows *sql.Rows, account accounts.AccountID) (scheduling.Booking, error) {
	var id, roomID, slotStart, createdAt int64
	var roomName string
	if err := rows.Scan(&id, &roomID, &roomName, &slotStart, &createdAt); err != nil {
		return scheduling.Booking{}, err
	}
	return scheduling.Booking{
		ID:        scheduling.BookingID(id),
		RoomID:    scheduling.RoomID(roomID),
		RoomName:  scheduling.RoomName(roomName),
		AccountID: account,
		Slot:      scheduling.StoredSlotStart(time.Unix(slotStart, 0)),
		Status:    scheduling.BookingConfirmed,
		CreatedAt: time.Unix(createdAt, 0).UTC(),
	}, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanBooking(row rowScanner) (scheduling.Booking, error) {
	var id, roomID, accountID, slotStart, createdAt int64
	var roomName, status string
	var cancelledAt sql.NullInt64
	if err := row.Scan(&id, &roomID, &roomName, &accountID, &slotStart, &status, &createdAt, &cancelledAt); err != nil {
		return scheduling.Booking{}, err
	}
	booking := scheduling.Booking{
		ID:        scheduling.BookingID(id),
		RoomID:    scheduling.RoomID(roomID),
		RoomName:  scheduling.RoomName(roomName),
		AccountID: accounts.AccountID(accountID),
		Slot:      scheduling.StoredSlotStart(time.Unix(slotStart, 0)),
		Status:    scheduling.BookingStatus(status),
		CreatedAt: time.Unix(createdAt, 0).UTC(),
	}
	if cancelledAt.Valid {
		booking.CancelledAt = time.Unix(cancelledAt.Int64, 0).UTC()
	}
	return booking, nil
}

func (t writeTx) FindRoom(ctx context.Context, id scheduling.RoomID) (scheduling.Room, error) {
	return findRoom(ctx, t.tx, id)
}

func (t writeTx) FindBooking(ctx context.Context, id scheduling.BookingID) (scheduling.Booking, error) {
	booking, err := scanBooking(t.tx.QueryRowContext(ctx, findBookingSQL, int64(id)))
	if errors.Is(err, sql.ErrNoRows) {
		return scheduling.Booking{}, scheduling.ErrBookingNotFound
	}
	return booking, err
}

func (t writeTx) SaveCancellation(ctx context.Context, booking scheduling.Booking) error {
	result, err := t.tx.ExecContext(ctx, saveCancellationSQL, booking.CancelledAt.Unix(), int64(booking.ID))
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return scheduling.ErrBookingCancelled
	}
	return nil
}

func (t writeTx) SaveMove(ctx context.Context, booking scheduling.Booking) error {
	slot := booking.Slot.Time().Unix()
	result, err := t.tx.ExecContext(ctx, saveMoveSQL, int64(booking.RoomID), slot, int64(booking.ID), slot)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return scheduling.ErrAlreadyBookedThatHour
	}
	return nil
}

func (t writeTx) HoldsBookingAt(ctx context.Context, account accounts.AccountID, slot scheduling.SlotStart) (bool, error) {
	var holds bool
	err := t.tx.QueryRowContext(ctx, holdsBookingSQL, int64(account), slot.Time().Unix()).Scan(&holds)
	return holds, err
}

const futureSlotCountsSQL = `SELECT slot_start, COUNT(*) FROM bookings
WHERE room_id = ? AND status = 'confirmed' AND slot_start > ?
GROUP BY slot_start
ORDER BY slot_start`

func (t writeTx) FutureSlotCounts(ctx context.Context, room scheduling.RoomID, startsAfter time.Time) (counts []scheduling.SlotCount, err error) {
	rows, err := t.tx.QueryContext(ctx, futureSlotCountsSQL, int64(room), startsAfter.UTC().Unix())
	if err != nil {
		return nil, err
	}
	defer closeRows(rows, &err)
	counts = []scheduling.SlotCount{}
	for rows.Next() {
		var slotStart int64
		var confirmed int
		if err = rows.Scan(&slotStart, &confirmed); err != nil {
			return nil, err
		}
		counts = append(counts, scheduling.SlotCount{Slot: scheduling.StoredSlotStart(time.Unix(slotStart, 0)), Confirmed: confirmed})
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return counts, nil
}

func (t writeTx) CountConfirmed(ctx context.Context, room scheduling.RoomID, slot scheduling.SlotStart) (int, error) {
	var confirmed int
	err := t.tx.QueryRowContext(ctx, countConfirmedSQL, int64(room), slot.Time().Unix()).Scan(&confirmed)
	return confirmed, err
}

func (t writeTx) InsertBooking(ctx context.Context, booking scheduling.NewBooking) (scheduling.Booking, error) {
	var id int64
	err := t.tx.QueryRowContext(ctx, insertBookingSQL,
		int64(booking.RoomID), int64(booking.AccountID), booking.Slot.Time().Unix(), booking.CreatedAt.UTC().Unix(),
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return scheduling.Booking{}, scheduling.ErrAlreadyBookedThatHour
	}
	if err != nil {
		return scheduling.Booking{}, err
	}
	return scheduling.Booking{
		ID:        scheduling.BookingID(id),
		RoomID:    booking.RoomID,
		AccountID: booking.AccountID,
		Slot:      booking.Slot,
		Status:    scheduling.BookingConfirmed,
		CreatedAt: booking.CreatedAt,
	}, nil
}
