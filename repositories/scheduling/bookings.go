package scheduling

import (
	"context"
	"fmt"

	accountsservice "roombooking/services/accounts"
	schedulingservice "roombooking/services/scheduling"
)

const slotOccupancySQL = `SELECT
	(SELECT COUNT(*) FROM bookings WHERE room_id = ? AND slot_start = ? AND status = ?),
	EXISTS (SELECT 1 FROM bookings WHERE account_id = ? AND slot_start = ? AND status = ?)`

const insertBookingSQL = `INSERT INTO bookings (room_id, account_id, slot_start, status, created_at)
VALUES (?, ?, ?, ?, ?)
RETURNING id`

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
