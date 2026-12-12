package booking

import (
	"database/sql"
	"errors"
	"room-booking/services/booking"
	"time"
)

func (s snapshot) Export(selection booking.Selection, write func(booking.ExportRow) error) (err error) {
	const fields = `SELECT b.id,b.room_id,b.start,b.status,b.created_ns,b.cancelled_ns,r.name,a.email
  FROM bookings b JOIN rooms r ON r.id=b.room_id JOIN accounts a ON a.id=b.owner_id
  WHERE b.start>=? AND b.start<?`
	const order = " ORDER BY b.start,b.room_id,b.id"
	args := []any{selection.Earliest.Unix(), selection.Until.Unix()}
	query := fields
	if selection.RoomID != 0 {
		query += " AND b.room_id=?"
		args = append(args, selection.RoomID)
	}
	rows, err := s.tx.QueryContext(s.ctx, query+order, args...)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		row, err := exportRow(rows)
		if err != nil {
			return err
		}
		if err := write(row); err != nil {
			return err
		}
	}
	return rows.Err()
}

func exportRow(rows *sql.Rows) (booking.ExportRow, error) {
	var row booking.ExportRow
	var start, created int64
	var cancelled sql.NullInt64
	err := rows.Scan(&row.ID, &row.RoomID, &start, &row.Status, &created, &cancelled, &row.RoomName, &row.Email)
	if err != nil {
		return row, err
	}
	row.Start = time.Unix(start, 0)
	row.Created = time.Unix(0, created)
	if cancelled.Valid {
		instant := time.Unix(0, cancelled.Int64)
		row.CancelledAt = &instant
	}
	return row, nil
}
