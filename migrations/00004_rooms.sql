-- +goose Up
CREATE TABLE rooms (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    name_key TEXT NOT NULL,
    capacity INTEGER NOT NULL CHECK (capacity BETWEEN 1 AND 500),
    state TEXT NOT NULL CHECK (state IN ('active','deleted')),
    created_at INTEGER NOT NULL
);

CREATE UNIQUE INDEX rooms_active_name_key ON rooms (name_key) WHERE state = 'active';

CREATE TABLE room_opening_hours (
    room_id INTEGER NOT NULL REFERENCES rooms(id),
    weekday INTEGER NOT NULL CHECK (weekday BETWEEN 0 AND 6),
    open_hour INTEGER NOT NULL,
    close_hour INTEGER NOT NULL,
    PRIMARY KEY (room_id, weekday)
);

-- +goose Down
DROP TABLE room_opening_hours;
DROP INDEX rooms_active_name_key;
DROP TABLE rooms;
