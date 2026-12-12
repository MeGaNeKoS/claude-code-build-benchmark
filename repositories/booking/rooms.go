package booking

import (
	"database/sql"
	"room-booking/services/booking"
	"time"
)

func (s snapshot) Rooms() ([]booking.Room, error) {
	rows, err := s.tx.QueryContext(s.ctx, "SELECT id,name,capacity FROM rooms WHERE deleted_ns IS NULL ORDER BY id")
	if err != nil {
		return nil, err
	}
	rooms, err := collect(rows, func(row *sql.Rows) (booking.Room, error) {
		var room booking.Room
		err := row.Scan(&room.ID, &room.Name, &room.Capacity)
		return room, err
	})
	if err != nil {
		return nil, err
	}
	for i := range rooms {
		if err := s.hours(&rooms[i]); err != nil {
			return nil, err
		}
	}
	return rooms, nil
}

func (s snapshot) Room(id int64) (booking.Room, error) {
	room := booking.Room{ID: id}
	err := s.tx.QueryRowContext(s.ctx, "SELECT name,capacity FROM rooms WHERE id=? AND deleted_ns IS NULL", id).Scan(&room.Name, &room.Capacity)
	if err == sql.ErrNoRows {
		return room, booking.ErrNotFound
	}
	if err != nil {
		return room, err
	}
	err = s.hours(&room)
	return room, err
}

func (s snapshot) hours(room *booking.Room) error {
	rows, err := s.tx.QueryContext(s.ctx, "SELECT weekday,start,end FROM opening_hours WHERE room_id=? ORDER BY weekday,start", room.ID)
	if err != nil {
		return err
	}
	room.Hours, err = collect(rows, func(row *sql.Rows) (booking.Period, error) {
		var h booking.Period
		err := row.Scan(&h.Weekday, &h.Start, &h.End)
		return h, err
	})
	return err
}

func (s snapshot) SaveRoom(room booking.Room) (int64, error) {
	var taken bool
	if err := s.tx.QueryRowContext(s.ctx, "SELECT EXISTS(SELECT 1 FROM rooms WHERE name=? AND id<>?)", room.Name, room.ID).Scan(&taken); err != nil {
		return 0, err
	}
	if taken {
		return 0, booking.ErrRoomName
	}
	if room.ID == 0 {
		if err := s.tx.QueryRowContext(s.ctx, "INSERT INTO rooms(name,capacity) VALUES(?,?) RETURNING id", room.Name, room.Capacity).Scan(&room.ID); err != nil {
			return 0, err
		}
	} else {
		if _, err := s.tx.ExecContext(s.ctx, "UPDATE rooms SET name=?,capacity=? WHERE id=?", room.Name, room.Capacity, room.ID); err != nil {
			return 0, err
		}
		if _, err := s.tx.ExecContext(s.ctx, "DELETE FROM opening_hours WHERE room_id=?", room.ID); err != nil {
			return 0, err
		}
	}
	for _, h := range room.Hours {
		if _, err := s.tx.ExecContext(s.ctx, "INSERT INTO opening_hours(room_id,weekday,start,end) VALUES(?,?,?,?)", room.ID, h.Weekday, h.Start, h.End); err != nil {
			return 0, err
		}
	}
	return room.ID, nil
}

func (s snapshot) Retire(id int64, now time.Time) error {
	_, err := s.tx.ExecContext(s.ctx, "UPDATE rooms SET deleted_ns=? WHERE id=?", now.UnixNano(), id)
	return err
}
