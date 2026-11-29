package bookingrepo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"roombooking/infrastructure/sqlite"
	"roombooking/services/booking"
)

const (
	insertRoomQuery      = `INSERT INTO rooms (name, name_key, capacity, created_at) VALUES (?, ?, ?, ?) RETURNING id`
	insertRoomHourQuery  = `INSERT INTO room_hours (room_id, weekday, open_hour, close_hour) VALUES (?, ?, ?, ?)`
	updateRoomQuery      = `UPDATE rooms SET name = ?, name_key = ?, capacity = ? WHERE id = ? AND deleted_at IS NULL`
	deleteRoomHoursQuery = `DELETE FROM room_hours WHERE room_id = ?`
	markRoomDeletedQuery = `UPDATE rooms SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL`
	findLiveRoomQuery    = `SELECT id, name, capacity FROM rooms WHERE id = ? AND deleted_at IS NULL`
	listLiveRoomsQuery   = `SELECT id, name, capacity FROM rooms WHERE deleted_at IS NULL ORDER BY name_key, id`
	roomHoursQuery       = `SELECT weekday, open_hour, close_hour FROM room_hours WHERE room_id = ?`
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) CreateRoom(ctx context.Context, room booking.NewRoom) (created booking.Room, err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return booking.Room{}, fmt.Errorf("begin room create: %w", err)
	}
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			err = errors.Join(err, fmt.Errorf("roll back room create: %w", rollbackErr))
		}
	}()
	id, err := insertRoom(ctx, tx, room)
	if err != nil {
		return booking.Room{}, err
	}
	if err := insertHours(ctx, tx, id, room.Input.Hours); err != nil {
		return booking.Room{}, err
	}
	if err := tx.Commit(); err != nil {
		return booking.Room{}, fmt.Errorf("commit room create: %w", err)
	}
	return booking.Room{ID: id, Name: room.Input.Name, Capacity: room.Input.Capacity, Hours: room.Input.Hours}, nil
}

func insertRoom(ctx context.Context, tx *sql.Tx, room booking.NewRoom) (booking.RoomID, error) {
	var id int64
	err := tx.QueryRowContext(ctx, insertRoomQuery, room.Input.Name, room.NameKey, room.Input.Capacity, room.CreatedAt.Unix()).Scan(&id)
	if sqlite.IsUniqueViolation(err) {
		return 0, booking.ErrRoomNameTaken
	}
	if err != nil {
		return 0, fmt.Errorf("insert room: %w", err)
	}
	return booking.RoomID(id), nil
}

func insertHours(ctx context.Context, tx *sql.Tx, id booking.RoomID, hours booking.WeeklyHours) error {
	for index, day := range hours {
		if day.Closed {
			continue
		}
		if _, err := tx.ExecContext(ctx, insertRoomHourQuery, int64(id), index, day.Open, day.Close); err != nil {
			return fmt.Errorf("insert room hours: %w", err)
		}
	}
	return nil
}

func (t *bookingTx) MarkRoomDeleted(ctx context.Context, room booking.RoomID, at time.Time) error {
	if _, err := t.tx.ExecContext(ctx, markRoomDeletedQuery, at.Unix(), int64(room)); err != nil {
		return fmt.Errorf("mark room deleted: %w", err)
	}
	return nil
}

func (t *bookingTx) UpdateRoom(ctx context.Context, update booking.RoomUpdate) (booking.Room, error) {
	if err := updateRoomRow(ctx, t.tx, update); err != nil {
		return booking.Room{}, err
	}
	if err := replaceHours(ctx, t.tx, update.ID, update.Input.Hours); err != nil {
		return booking.Room{}, err
	}
	return findLiveRoom(ctx, t.tx, update.ID)
}

func updateRoomRow(ctx context.Context, tx *sql.Tx, update booking.RoomUpdate) error {
	_, err := tx.ExecContext(ctx, updateRoomQuery, update.Input.Name, update.NameKey, update.Input.Capacity, int64(update.ID))
	if sqlite.IsUniqueViolation(err) {
		return booking.ErrRoomNameTaken
	}
	if err != nil {
		return fmt.Errorf("update room: %w", err)
	}
	return nil
}

func replaceHours(ctx context.Context, tx *sql.Tx, id booking.RoomID, hours booking.WeeklyHours) error {
	if _, err := tx.ExecContext(ctx, deleteRoomHoursQuery, int64(id)); err != nil {
		return fmt.Errorf("clear room hours: %w", err)
	}
	return insertHours(ctx, tx, id, hours)
}

func (s *Store) ListLiveRooms(ctx context.Context) ([]booking.Room, error) {
	rooms, err := s.scanLiveRooms(ctx)
	if err != nil {
		return nil, err
	}
	for index := range rooms {
		hours, err := loadHours(ctx, s.db, rooms[index].ID)
		if err != nil {
			return nil, err
		}
		rooms[index].Hours = hours
	}
	return rooms, nil
}

func (s *Store) scanLiveRooms(ctx context.Context) (rooms []booking.Room, err error) {
	rows, err := s.db.QueryContext(ctx, listLiveRoomsQuery)
	if err != nil {
		return nil, fmt.Errorf("list live rooms: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var room booking.Room
		var id int64
		if err := rows.Scan(&id, &room.Name, &room.Capacity); err != nil {
			return nil, fmt.Errorf("scan room: %w", err)
		}
		room.ID = booking.RoomID(id)
		rooms = append(rooms, room)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read rooms: %w", err)
	}
	return rooms, nil
}

func (s *Store) FindLiveRoom(ctx context.Context, id booking.RoomID) (booking.Room, error) {
	return findLiveRoom(ctx, s.db, id)
}

func findLiveRoom(ctx context.Context, q querier, id booking.RoomID) (booking.Room, error) {
	var room booking.Room
	var rawID int64
	err := q.QueryRowContext(ctx, findLiveRoomQuery, int64(id)).Scan(&rawID, &room.Name, &room.Capacity)
	if errors.Is(err, sql.ErrNoRows) {
		return booking.Room{}, booking.ErrRoomNotFound
	}
	if err != nil {
		return booking.Room{}, fmt.Errorf("find live room: %w", err)
	}
	room.ID = booking.RoomID(rawID)
	room.Hours, err = loadHours(ctx, q, room.ID)
	if err != nil {
		return booking.Room{}, err
	}
	return room, nil
}

func loadHours(ctx context.Context, q querier, id booking.RoomID) (hours booking.WeeklyHours, err error) {
	for index := range hours {
		hours[index].Closed = true
	}
	rows, err := q.QueryContext(ctx, roomHoursQuery, int64(id))
	if err != nil {
		return hours, fmt.Errorf("load room hours: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var weekday, open, closing int
		if err := rows.Scan(&weekday, &open, &closing); err != nil {
			return hours, fmt.Errorf("scan room hours: %w", err)
		}
		hours[weekday] = booking.DayHours{Open: open, Close: closing}
	}
	if err := rows.Err(); err != nil {
		return hours, fmt.Errorf("read room hours: %w", err)
	}
	return hours, nil
}
