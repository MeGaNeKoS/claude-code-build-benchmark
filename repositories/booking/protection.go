package booking

import (
	"database/sql"
	"room-booking/services/booking"
	"time"
)

func (s snapshot) Future(id int64, after time.Time) ([]booking.Count, error) {
	rows, err := s.tx.QueryContext(s.ctx, `SELECT start,count(*) FROM bookings WHERE room_id=? AND start>? AND status='confirmed' GROUP BY start ORDER BY start`, id, after.Unix())
	if err != nil {
		return nil, err
	}
	return collect(rows, func(row *sql.Rows) (booking.Count, error) {
		var start int64
		var taken int
		err := row.Scan(&start, &taken)
		return booking.Count{Start: time.Unix(start, 0), Taken: taken}, err
	})
}
