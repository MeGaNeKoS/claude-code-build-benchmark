package scheduling

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	schedulingservice "roombooking/services/scheduling"
)

const insertRoomSQL = `INSERT INTO rooms (name, capacity, status, created_at)
VALUES (?, ?, ?, ?)
RETURNING id`

const insertRoomHoursSQL = `INSERT INTO room_hours (room_id, weekday, open_hour, close_hour)
VALUES (?, ?, ?, ?)`

const listActiveRoomsSQL = `SELECT id, name, capacity FROM rooms
WHERE status = ?
ORDER BY name COLLATE NOCASE, id`

const findActiveRoomSQL = `SELECT id, name, capacity FROM rooms
WHERE id = ? AND status = ?`

const loadRoomHoursSQLFormat = `SELECT room_id, weekday, open_hour, close_hour FROM room_hours
WHERE room_id IN (%s)`

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) InTransaction(ctx context.Context, fn func(tx schedulingservice.Tx) error) (err error) {
	sqlTx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin room transaction: %w", err)
	}
	defer func() { err = settleTransaction(sqlTx, err) }()

	if err := fn(&transaction{tx: sqlTx}); err != nil {
		return err
	}
	if err := sqlTx.Commit(); err != nil {
		return fmt.Errorf("commit room transaction: %w", err)
	}
	return nil
}

type transaction struct {
	tx *sql.Tx
}

func (t *transaction) InsertRoom(ctx context.Context, spec schedulingservice.RoomSpec, createdAt time.Time) (schedulingservice.Room, error) {
	var id int64
	err := t.tx.QueryRowContext(ctx, insertRoomSQL,
		string(spec.Name),
		int(spec.Capacity),
		string(schedulingservice.RoomActive),
		createdAt.UTC().Unix(),
	).Scan(&id)
	if isUniqueViolation(err) {
		return schedulingservice.Room{}, schedulingservice.ErrRoomNameTaken
	}
	if err != nil {
		return schedulingservice.Room{}, fmt.Errorf("insert room: %w", err)
	}
	roomID := schedulingservice.RoomID(id)
	for day, span := range spec.Hours {
		if _, err := t.tx.ExecContext(ctx, insertRoomHoursSQL, id, int(day), span.Open, span.Close); err != nil {
			return schedulingservice.Room{}, fmt.Errorf("insert room hours: %w", err)
		}
	}
	return schedulingservice.Room{
		ID:       roomID,
		Name:     spec.Name,
		Capacity: spec.Capacity,
		Hours:    spec.Hours,
		Status:   schedulingservice.RoomActive,
	}, nil
}

func (t *transaction) ListActiveRooms(ctx context.Context) (rooms []schedulingservice.Room, err error) {
	rows, err := t.tx.QueryContext(ctx, listActiveRoomsSQL, string(schedulingservice.RoomActive))
	if err != nil {
		return nil, fmt.Errorf("list rooms: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()

	for rows.Next() {
		room, err := scanRoom(rows)
		if err != nil {
			return nil, err
		}
		rooms = append(rooms, room)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read rooms: %w", err)
	}
	if err := t.attachHours(ctx, rooms); err != nil {
		return nil, err
	}
	return rooms, nil
}

func (t *transaction) FindActiveRoom(ctx context.Context, id schedulingservice.RoomID) (schedulingservice.Room, error) {
	room, err := scanRoom(t.tx.QueryRowContext(ctx, findActiveRoomSQL, int64(id), string(schedulingservice.RoomActive)))
	if errors.Is(err, sql.ErrNoRows) {
		return schedulingservice.Room{}, schedulingservice.ErrRoomNotFound
	}
	if err != nil {
		return schedulingservice.Room{}, err
	}
	rooms := []schedulingservice.Room{room}
	if err := t.attachHours(ctx, rooms); err != nil {
		return schedulingservice.Room{}, err
	}
	return rooms[0], nil
}

func (t *transaction) attachHours(ctx context.Context, rooms []schedulingservice.Room) error {
	roomIDs := make([]schedulingservice.RoomID, len(rooms))
	for i, room := range rooms {
		roomIDs[i] = room.ID
	}
	hours, err := loadOpeningHours(ctx, t.tx, roomIDs)
	if err != nil {
		return err
	}
	for i := range rooms {
		rooms[i].Hours = hours[rooms[i].ID]
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanRoom(scanner rowScanner) (schedulingservice.Room, error) {
	var id, capacity int64
	var name string
	if err := scanner.Scan(&id, &name, &capacity); err != nil {
		return schedulingservice.Room{}, err
	}
	return schedulingservice.Room{
		ID:       schedulingservice.RoomID(id),
		Name:     schedulingservice.RoomName(name),
		Capacity: schedulingservice.Capacity(capacity),
		Status:   schedulingservice.RoomActive,
	}, nil
}

func loadOpeningHours(ctx context.Context, tx *sql.Tx, roomIDs []schedulingservice.RoomID) (hours map[schedulingservice.RoomID]schedulingservice.OpeningHours, err error) {
	hours = make(map[schedulingservice.RoomID]schedulingservice.OpeningHours, len(roomIDs))
	args := make([]any, len(roomIDs))
	for i, id := range roomIDs {
		hours[id] = schedulingservice.OpeningHours{}
		args[i] = int64(id)
	}
	if len(roomIDs) == 0 {
		return hours, nil
	}

	query := fmt.Sprintf(loadRoomHoursSQLFormat, strings.TrimSuffix(strings.Repeat("?, ", len(roomIDs)), ", "))
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("load room hours: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()

	for rows.Next() {
		var roomID, weekday, openHour, closeHour int64
		if err := rows.Scan(&roomID, &weekday, &openHour, &closeHour); err != nil {
			return nil, fmt.Errorf("scan room hours: %w", err)
		}
		hours[schedulingservice.RoomID(roomID)][time.Weekday(weekday)] = schedulingservice.HourRange{
			Open:  int(openHour),
			Close: int(closeHour),
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read room hours: %w", err)
	}
	return hours, nil
}

func settleTransaction(tx *sql.Tx, err error) error {
	rollbackErr := tx.Rollback()
	if rollbackErr == nil || errors.Is(rollbackErr, sql.ErrTxDone) {
		return err
	}
	return errors.Join(err, fmt.Errorf("roll back room transaction: %w", rollbackErr))
}

func isUniqueViolation(err error) bool {
	var sqliteErr *sqlite.Error
	return errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE
}
