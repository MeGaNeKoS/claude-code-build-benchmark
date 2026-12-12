package reservations

import (
	"context"
	"database/sql"

	reservationservice "room-booking/services/reservations"
)

func (s *Store) StreamExport(ctx context.Context, window reservationservice.ExportWindow, emit func(reservationservice.ExportBooking) error) (err error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return storageError("begin export snapshot", err)
	}
	defer rollback(tx, &err)
	if window.RoomID != nil {
		if err := checkExportRoom(ctx, tx, *window.RoomID); err != nil {
			return err
		}
	}
	rows, err := exportRows(ctx, tx, window)
	if err != nil {
		return err
	}
	defer closeRows(rows, &err)
	for rows.Next() {
		row, err := scanExportBooking(rows)
		if err != nil {
			return err
		}
		if err := emit(row); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return storageError("iterate export bookings", err)
	}
	return nil
}

func checkExportRoom(ctx context.Context, tx *sql.Tx, id reservationservice.RoomID) error {
	var exists bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM rooms WHERE id = ?)", id).Scan(&exists); err != nil {
		return storageError("read export room", err)
	}
	if !exists {
		return reservationservice.ErrNotFound
	}
	return nil
}

func exportRows(ctx context.Context, tx *sql.Tx, window reservationservice.ExportWindow) (*sql.Rows, error) {
	query := "SELECT " + bookingColumns + `, a.email, r.name
		FROM bookings b JOIN accounts a ON b.account_id = a.id JOIN rooms r ON b.room_id = r.id
		WHERE b.starts_at >= ? AND b.starts_at < ?`
	args := []any{window.From.Unix(), window.Until.Unix()}
	if window.RoomID != nil {
		query += " AND b.room_id = ?"
		args = append(args, *window.RoomID)
	}
	rows, err := tx.QueryContext(ctx, query+" ORDER BY b.starts_at, b.id", args...)
	if err != nil {
		return nil, storageError("read export bookings", err)
	}
	return rows, nil
}

func scanExportBooking(row rowScanner) (reservationservice.ExportBooking, error) {
	var email, name string
	booking, err := scanBooking(row, &email, &name)
	if err != nil {
		return reservationservice.ExportBooking{}, storageError("scan export booking", err)
	}
	address, err := storedBookingEmail(email)
	if err != nil {
		return reservationservice.ExportBooking{}, err
	}
	return reservationservice.ExportBooking{Booking: booking, RoomName: name, Email: address}, nil
}
