package scheduling

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"roombooking/services/scheduling"
)

const insertRoomSQL = `INSERT INTO rooms (name, name_key, capacity, state, created_at)
VALUES (?, ?, ?, 'active', ?)
ON CONFLICT DO NOTHING
RETURNING id`

const insertOpeningHoursSQL = `INSERT INTO room_opening_hours (room_id, weekday, open_hour, close_hour)
VALUES (?, ?, ?, ?)`

const roomRowsSQL = `SELECT rooms.id, rooms.name, rooms.capacity, room_opening_hours.weekday, room_opening_hours.open_hour, room_opening_hours.close_hour
FROM rooms
LEFT JOIN room_opening_hours ON room_opening_hours.room_id = rooms.id
WHERE rooms.state = 'active'`

const listRoomsSQL = roomRowsSQL + ` ORDER BY rooms.name_key, rooms.id, room_opening_hours.weekday`

const findRoomSQL = roomRowsSQL + ` AND rooms.id = ? ORDER BY room_opening_hours.weekday`

type roomRow struct {
	id        scheduling.RoomID
	name      scheduling.RoomName
	capacity  scheduling.Capacity
	weekday   sql.NullInt64
	openHour  sql.NullInt64
	closeHour sql.NullInt64
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) CreateRoom(ctx context.Context, room scheduling.NewRoom) (created scheduling.Room, err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return scheduling.Room{}, err
	}
	defer rollbackOnExit(tx, &err)
	id, err := insertRoom(ctx, tx, room)
	if err != nil {
		return scheduling.Room{}, err
	}
	if err = insertOpeningHours(ctx, tx, id, room.Hours); err != nil {
		return scheduling.Room{}, err
	}
	if err = tx.Commit(); err != nil {
		return scheduling.Room{}, err
	}
	return scheduling.Room{ID: id, Name: room.Name, Capacity: room.Capacity, Hours: room.Hours}, nil
}

func rollbackOnExit(tx *sql.Tx, err *error) {
	if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
		*err = errors.Join(*err, rollbackErr)
	}
}

func insertRoom(ctx context.Context, tx *sql.Tx, room scheduling.NewRoom) (scheduling.RoomID, error) {
	var id int64
	err := tx.QueryRowContext(ctx, insertRoomSQL,
		string(room.Name), room.NameKey, int(room.Capacity), room.CreatedAt.UTC().Unix(),
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, scheduling.ErrRoomNameTaken
	}
	if err != nil {
		return 0, err
	}
	return scheduling.RoomID(id), nil
}

func insertOpeningHours(ctx context.Context, tx *sql.Tx, roomID scheduling.RoomID, hours scheduling.OpeningHours) error {
	for day, hourRange := range hours {
		_, err := tx.ExecContext(ctx, insertOpeningHoursSQL,
			int64(roomID), int(day), hourRange.Open, hourRange.Close,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) ListRooms(ctx context.Context) (rooms []scheduling.Room, err error) {
	rows, err := s.db.QueryContext(ctx, listRoomsSQL)
	if err != nil {
		return nil, err
	}
	defer closeRows(rows, &err)
	return collectRooms(rows)
}

func (s *Store) FindRoom(ctx context.Context, id scheduling.RoomID) (scheduling.Room, error) {
	return findRoom(ctx, s.db, id)
}

const roomEverExistedSQL = `SELECT EXISTS (SELECT 1 FROM rooms WHERE id = ?)`

func (s *Store) RoomEverExisted(ctx context.Context, id scheduling.RoomID) (bool, error) {
	var exists bool
	err := s.db.QueryRowContext(ctx, roomEverExistedSQL, int64(id)).Scan(&exists)
	return exists, err
}

const updateRoomSQL = `UPDATE rooms SET name = ?, name_key = ?, capacity = ?
WHERE id = ? AND state = 'active'
AND NOT EXISTS (
SELECT 1 FROM rooms AS other
WHERE other.name_key = ? AND other.state = 'active' AND other.id <> rooms.id)`

const deleteOpeningHoursSQL = `DELETE FROM room_opening_hours WHERE room_id = ?`

const markRoomDeletedSQL = `UPDATE rooms SET state = 'deleted' WHERE id = ? AND state = 'active'`

func (t writeTx) MarkRoomDeleted(ctx context.Context, room scheduling.RoomID) error {
	result, err := t.tx.ExecContext(ctx, markRoomDeletedSQL, int64(room))
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return scheduling.ErrRoomNotFound
	}
	return nil
}

func (t writeTx) UpdateRoom(ctx context.Context, room scheduling.Room, nameKey string) error {
	result, err := t.tx.ExecContext(ctx, updateRoomSQL,
		string(room.Name), nameKey, int(room.Capacity), int64(room.ID), nameKey,
	)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return scheduling.ErrRoomNameTaken
	}
	if _, err = t.tx.ExecContext(ctx, deleteOpeningHoursSQL, int64(room.ID)); err != nil {
		return err
	}
	return insertOpeningHours(ctx, t.tx, room.ID, room.Hours)
}

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func findRoom(ctx context.Context, db queryer, id scheduling.RoomID) (room scheduling.Room, err error) {
	rows, err := db.QueryContext(ctx, findRoomSQL, int64(id))
	if err != nil {
		return scheduling.Room{}, err
	}
	defer closeRows(rows, &err)
	rooms, err := collectRooms(rows)
	if err != nil {
		return scheduling.Room{}, err
	}
	if len(rooms) == 0 {
		return scheduling.Room{}, scheduling.ErrRoomNotFound
	}
	return rooms[0], nil
}

func closeRows(rows *sql.Rows, err *error) {
	if closeErr := rows.Close(); closeErr != nil {
		*err = errors.Join(*err, closeErr)
	}
}

func collectRooms(rows *sql.Rows) ([]scheduling.Room, error) {
	rooms := []scheduling.Room{}
	for rows.Next() {
		row, err := scanRoomRow(rows)
		if err != nil {
			return nil, err
		}
		rooms = appendRoomRow(rooms, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return rooms, nil
}

func scanRoomRow(rows *sql.Rows) (roomRow, error) {
	var row roomRow
	var id int64
	var capacity int64
	var name string
	err := rows.Scan(&id, &name, &capacity, &row.weekday, &row.openHour, &row.closeHour)
	if err != nil {
		return roomRow{}, err
	}
	row.id = scheduling.RoomID(id)
	row.name = scheduling.RoomName(name)
	row.capacity = scheduling.Capacity(capacity)
	return row, nil
}

func appendRoomRow(rooms []scheduling.Room, row roomRow) []scheduling.Room {
	if len(rooms) == 0 || rooms[len(rooms)-1].ID != row.id {
		rooms = append(rooms, scheduling.Room{
			ID:       row.id,
			Name:     row.name,
			Capacity: row.capacity,
			Hours:    scheduling.OpeningHours{},
		})
	}
	if row.weekday.Valid {
		last := &rooms[len(rooms)-1]
		last.Hours[time.Weekday(row.weekday.Int64)] = scheduling.HourRange{
			Open:  int(row.openHour.Int64),
			Close: int(row.closeHour.Int64),
		}
	}
	return rooms
}
