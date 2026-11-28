package booking

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"roombooking/services/booking"
)

const (
	bookingByIDQuery        = `SELECT ` + bookingColumns + ` FROM bookings WHERE id = ?`
	updateBookingStateQuery = `UPDATE bookings SET state = ?, cancelled_at = ? WHERE id = ?`
	updateBookingSlotQuery  = `UPDATE bookings SET room_id = ?, start_at = ? WHERE id = ?`
)

func (s *Store) CancelBooking(ctx context.Context, cancel booking.BookingCancel) (cancelled booking.Booking, err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return booking.Booking{}, storeError(err)
	}
	defer rollbackUnlessCommitted(tx, &err)
	current, err := bookingByID(ctx, tx, cancel.ID)
	if err != nil {
		return booking.Booking{}, err
	}
	vacated, err := loadVacatedQueue(ctx, tx, current)
	if err != nil {
		return booking.Booking{}, err
	}
	outcome, err := cancel.Decide(booking.CancelView{Current: current, Vacated: vacated})
	if err != nil {
		return booking.Booking{}, err
	}
	if err = updateBookingState(ctx, tx, outcome.Booking); err != nil {
		return booking.Booking{}, err
	}
	if err = writePromotion(ctx, tx, outcome.Promotion); err != nil {
		return booking.Booking{}, err
	}
	cancelled = outcome.Booking
	return cancelled, storeError(tx.Commit())
}

func (s *Store) RescheduleBooking(ctx context.Context, move booking.BookingMove) (moved booking.Booking, err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return booking.Booking{}, storeError(err)
	}
	defer rollbackUnlessCommitted(tx, &err)
	current, err := bookingByID(ctx, tx, move.ID)
	if err != nil {
		return booking.Booking{}, err
	}
	target, err := loadMoveTarget(ctx, tx, current, move.RoomID, move.Start)
	if err != nil {
		return booking.Booking{}, err
	}
	vacated, err := loadVacatedQueue(ctx, tx, current)
	if err != nil {
		return booking.Booking{}, err
	}
	outcome, err := move.Decide(booking.MoveView{Current: current, Target: target, Vacated: vacated})
	if err != nil {
		return booking.Booking{}, err
	}
	moved = outcome.Booking
	if err = updateBookingSlot(ctx, tx, moved); err != nil {
		return booking.Booking{}, err
	}
	if err = endEntries(ctx, tx, outcome.Dropped); err != nil {
		return booking.Booking{}, err
	}
	if err = writePromotion(ctx, tx, outcome.Promotion); err != nil {
		return booking.Booking{}, err
	}
	return moved, storeError(tx.Commit())
}

func bookingByID(ctx context.Context, querier rowQuerier, id booking.BookingID) (booking.Booking, error) {
	found, err := scanBooking(querier.QueryRowContext(ctx, bookingByIDQuery, string(id)))
	if errors.Is(err, sql.ErrNoRows) {
		return booking.Booking{}, booking.ErrBookingNotFound
	}
	if err != nil {
		return booking.Booking{}, storeError(err)
	}
	return found, nil
}

func loadMoveTarget(ctx context.Context, tx *sql.Tx, current booking.Booking, roomID booking.RoomID, start time.Time) (*booking.SlotView, error) {
	candidate := current
	candidate.RoomID = roomID
	candidate.Start = start
	view, err := loadSlotView(ctx, tx, candidate)
	if errors.Is(err, booking.ErrRoomNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &view, nil
}

func updateBookingState(ctx context.Context, tx *sql.Tx, b booking.Booking) error {
	_, err := tx.ExecContext(ctx, updateBookingStateQuery, string(b.State), nullableSeconds(b.CancelledAt), string(b.ID))
	return bookingWriteError(err)
}

func updateBookingSlot(ctx context.Context, tx *sql.Tx, b booking.Booking) error {
	_, err := tx.ExecContext(ctx, updateBookingSlotQuery, string(b.RoomID), b.Start.Unix(), string(b.ID))
	return bookingWriteError(err)
}
