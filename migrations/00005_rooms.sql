-- +goose Up
CREATE TABLE rooms (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    capacity INTEGER NOT NULL CHECK (capacity BETWEEN 1 AND 1000),
    status TEXT NOT NULL CHECK (status IN ('active', 'deleted')),
    created_at INTEGER NOT NULL,
    deleted_at INTEGER
);

CREATE UNIQUE INDEX rooms_active_name ON rooms (name COLLATE NOCASE) WHERE status = 'active';

CREATE TABLE room_hours (
    room_id INTEGER NOT NULL REFERENCES rooms(id),
    weekday INTEGER NOT NULL CHECK (weekday BETWEEN 0 AND 6),
    open_hour INTEGER NOT NULL,
    close_hour INTEGER NOT NULL,
    PRIMARY KEY (room_id, weekday),
    CHECK (0 <= open_hour AND open_hour < close_hour AND close_hour <= 24)
);

-- +goose Down
DROP TABLE room_hours;
DROP INDEX rooms_active_name;
DROP TABLE rooms;
