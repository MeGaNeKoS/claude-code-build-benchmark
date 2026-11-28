package booking

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"roombooking/services/booking"
)

func (s *Store) CreateRoom(ctx context.Context, room booking.Room) error {
	hoursText, err := encodeHours(room.Hours)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO rooms (id, name, name_key, capacity, opening_hours, created_at, deleted_at)
		 VALUES (?, ?, ?, ?, ?, ?, NULL)`,
		string(room.ID), room.Name, booking.RoomNameKey(room.Name), room.Capacity, hoursText, room.CreatedAt.Unix())
	return storeError(err)
}

func (s *Store) Rooms(ctx context.Context) (rooms []booking.Room, err error) {
	rows, err := s.db.QueryContext(ctx, liveRoomsQuery+` ORDER BY name_key, id`)
	if err != nil {
		return nil, storeError(err)
	}
	defer func() {
		if closeErr := rows.Close(); err == nil && closeErr != nil {
			rooms, err = nil, storeError(closeErr)
		}
	}()
	for rows.Next() {
		room, scanErr := scanRoom(rows)
		if scanErr != nil {
			return nil, storeError(scanErr)
		}
		rooms = append(rooms, room)
	}
	if err = rows.Err(); err != nil {
		return nil, storeError(err)
	}
	return rooms, nil
}

func (s *Store) RoomByID(ctx context.Context, id booking.RoomID) (booking.Room, error) {
	return liveRoomByID(ctx, s.db, id)
}

func liveRoomByID(ctx context.Context, querier rowQuerier, id booking.RoomID) (booking.Room, error) {
	return roomWhere(ctx, querier, liveRoomsQuery+` AND id = ?`, id)
}

func roomWhere(ctx context.Context, querier rowQuerier, query string, id booking.RoomID) (booking.Room, error) {
	room, err := scanRoom(querier.QueryRowContext(ctx, query, string(id)))
	if errors.Is(err, sql.ErrNoRows) {
		return booking.Room{}, booking.ErrRoomNotFound
	}
	if err != nil {
		return booking.Room{}, storeError(err)
	}
	return room, nil
}

const (
	roomsQuery     = `SELECT id, name, capacity, opening_hours, created_at FROM rooms`
	liveRoomsQuery = roomsQuery + ` WHERE deleted_at IS NULL`
)

type rowScanner interface {
	Scan(dest ...any) error
}

func scanRoom(scanner rowScanner) (booking.Room, error) {
	var (
		id, name, hoursText string
		capacity            int
		createdAtSeconds    int64
	)
	if err := scanner.Scan(&id, &name, &capacity, &hoursText, &createdAtSeconds); err != nil {
		return booking.Room{}, err
	}
	hours, err := decodeHours(hoursText)
	if err != nil {
		return booking.Room{}, err
	}
	return booking.Room{
		ID:        booking.RoomID(id),
		Name:      name,
		Capacity:  capacity,
		Hours:     hours,
		CreatedAt: time.Unix(createdAtSeconds, 0).UTC(),
	}, nil
}
