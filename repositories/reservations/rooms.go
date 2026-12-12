package reservations

import (
	"context"
	"database/sql"
	"errors"
	"time"

	reservationservice "room-booking/services/reservations"
)

type roomQuery interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func (s *Store) Rooms(ctx context.Context, id *reservationservice.RoomID) ([]reservationservice.Room, error) {
	return activeRooms(ctx, s.db, id)
}

func (w writer) ActiveRoom(id reservationservice.RoomID) (reservationservice.Room, error) {
	rooms, err := activeRooms(w.ctx, w.tx, &id)
	if err != nil {
		return reservationservice.Room{}, err
	}
	if len(rooms) == 0 {
		return reservationservice.Room{}, reservationservice.ErrNotFound
	}
	return rooms[0], nil
}

func activeRooms(ctx context.Context, db roomQuery, id *reservationservice.RoomID) (_ []reservationservice.Room, err error) {
	if id == nil {
		return queryRooms(ctx, db, "r.deleted_at IS NULL")
	}
	return queryRooms(ctx, db, "r.deleted_at IS NULL AND r.id = ?", *id)
}

func queryRooms(ctx context.Context, db roomQuery, predicate string, arguments ...any) (_ []reservationservice.Room, err error) {
	const selectRooms = `
		SELECT r.id, r.name, r.capacity, r.deleted_at, o.weekday, o.opens, o.closes
		FROM rooms r LEFT JOIN opening_ranges o ON o.room_id = r.id AND r.deleted_at IS NULL WHERE `
	const order = " ORDER BY r.id, o.weekday, o.opens"
	rows, err := db.QueryContext(ctx, selectRooms+predicate+order, arguments...)
	if err != nil {
		return nil, storageError("read active rooms", err)
	}
	defer closeRows(rows, &err)
	return scanRooms(rows)
}

func scanRooms(rows *sql.Rows) ([]reservationservice.Room, error) {
	rooms := make([]reservationservice.Room, 0)
	for rows.Next() {
		var room reservationservice.Room
		var deleted, weekday, opens, closes sql.NullInt64
		if err := rows.Scan(&room.ID, &room.Name, &room.Capacity, &deleted, &weekday, &opens, &closes); err != nil {
			return nil, storageError("scan room", err)
		}
		if len(rooms) == 0 || rooms[len(rooms)-1].ID != room.ID {
			room.Ranges = []reservationservice.OpeningRange{}
			room.DeletedAt = nullableInstant(deleted)
			rooms = append(rooms, room)
		}
		if weekday.Valid {
			active := &rooms[len(rooms)-1]
			active.Ranges = append(active.Ranges, reservationservice.OpeningRange{
				Weekday: time.Weekday(weekday.Int64), Open: int(opens.Int64), Close: int(closes.Int64),
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, storageError("iterate room rows", err)
	}
	return rooms, nil
}

func (w writer) CreateRoom(spec reservationservice.RoomSpec) (reservationservice.RoomID, error) {
	const insert = `
		INSERT INTO rooms (name, capacity) VALUES (?, ?)
		ON CONFLICT(name) WHERE deleted_at IS NULL DO NOTHING RETURNING id`
	var id reservationservice.RoomID
	err := w.tx.QueryRowContext(w.ctx, insert, spec.Name, spec.Capacity).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, reservationservice.ErrRoomNameInUse
	}
	if err != nil {
		return 0, storageError("create room", err)
	}
	return id, w.insertRanges(id, spec.Ranges)
}

func (w writer) ReplaceRoom(room reservationservice.Room) error {
	const replace = `
		UPDATE rooms SET name = ?, capacity = ? WHERE id = ? AND NOT EXISTS (
			SELECT 1 FROM rooms WHERE name = ? AND deleted_at IS NULL AND id != ?
		) RETURNING id`
	var id reservationservice.RoomID
	err := w.tx.QueryRowContext(w.ctx, replace, room.Name, room.Capacity, room.ID, room.Name, room.ID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return reservationservice.ErrRoomNameInUse
	}
	if err != nil {
		return storageError("replace room", err)
	}
	if _, err := w.tx.ExecContext(w.ctx, "DELETE FROM opening_ranges WHERE room_id = ?", id); err != nil {
		return storageError("clear opening ranges", err)
	}
	return w.insertRanges(id, room.Ranges)
}

func (w writer) insertRanges(id reservationservice.RoomID, ranges []reservationservice.OpeningRange) error {
	const insert = "INSERT INTO opening_ranges (room_id, weekday, opens, closes) VALUES (?, ?, ?, ?)"
	for _, opening := range ranges {
		if _, err := w.tx.ExecContext(w.ctx, insert, id, opening.Weekday, opening.Open, opening.Close); err != nil {
			return storageError("insert opening range", err)
		}
	}
	return nil
}

func (w writer) DeleteRoom(id reservationservice.RoomID, now time.Time) error {
	const remove = "UPDATE rooms SET deleted_at = ? WHERE id = ?"
	if _, err := w.tx.ExecContext(w.ctx, remove, now.Unix(), id); err != nil {
		return storageError("delete room", err)
	}
	return nil
}
