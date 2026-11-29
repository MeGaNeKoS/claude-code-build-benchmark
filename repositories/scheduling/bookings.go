package scheduling

import (
	"context"
	"database/sql"
	"errors"

	"roombooking/services/accounts"
	"roombooking/services/scheduling"
)

const insertBookingSQL = `INSERT INTO bookings (room_id, account_id, slot_start, status, created_at, cancelled_at)
VALUES (?, ?, ?, 'confirmed', ?, NULL)
ON CONFLICT DO NOTHING
RETURNING id`

const countConfirmedSQL = `SELECT COUNT(*) FROM bookings
WHERE room_id = ? AND slot_start = ? AND status = 'confirmed'`

const holdsBookingSQL = `SELECT EXISTS (
SELECT 1 FROM bookings
WHERE account_id = ? AND slot_start = ? AND status = 'confirmed')`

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

func (t writeTx) FindRoom(ctx context.Context, id scheduling.RoomID) (scheduling.Room, error) {
	return findRoom(ctx, t.tx, id)
}

func (t writeTx) HoldsBookingAt(ctx context.Context, account accounts.AccountID, slot scheduling.SlotStart) (bool, error) {
	var holds bool
	err := t.tx.QueryRowContext(ctx, holdsBookingSQL, int64(account), slot.Time().Unix()).Scan(&holds)
	return holds, err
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
