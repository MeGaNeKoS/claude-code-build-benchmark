package booking

import (
	"database/sql"
	"room-booking/services/booking"
)

func (s snapshot) Occupants(slot booking.Slot) ([]string, error) {
	rows, err := s.tx.QueryContext(s.ctx, `SELECT a.email FROM bookings b JOIN accounts a ON a.id=b.owner_id
  WHERE b.room_id=? AND b.start=? AND b.status='confirmed' ORDER BY b.id`, slot.RoomID, slot.Start.Unix())
	if err != nil {
		return nil, err
	}
	return collect(rows, func(row *sql.Rows) (string, error) {
		var email string
		err := row.Scan(&email)
		return email, err
	})
}

func (s snapshot) Taken(slot booking.Slot) (int, error) {
	var count int
	err := s.tx.QueryRowContext(s.ctx, "SELECT COUNT(*) FROM bookings WHERE room_id=? AND start=? AND status='confirmed'", slot.RoomID, slot.Start.Unix()).Scan(&count)
	return count, err
}
