package booking

import "room-booking/services/booking"

func (s snapshot) Update(item booking.Reservation) error {
	var cancelled *int64
	if item.CancelledAt != nil {
		instant := item.CancelledAt.UnixNano()
		cancelled = &instant
	}
	_, err := s.tx.ExecContext(s.ctx, `UPDATE bookings SET room_id=?,start=?,status=?,cancelled_ns=? WHERE id=? AND owner_id=?`,
		item.RoomID, item.Start.Unix(), item.Status, cancelled, item.ID, item.OwnerID)
	return err
}
