-- +goose Up
CREATE TABLE rooms (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    name_key TEXT NOT NULL,
    capacity INTEGER NOT NULL CHECK (capacity BETWEEN 1 AND 500),
    created_at INTEGER NOT NULL,
    deleted_at INTEGER
);

CREATE UNIQUE INDEX rooms_name_key_live ON rooms (name_key) WHERE deleted_at IS NULL;

CREATE TABLE room_hours (
    room_id INTEGER NOT NULL REFERENCES rooms (id),
    weekday INTEGER NOT NULL CHECK (weekday BETWEEN 0 AND 6),
    open_hour INTEGER NOT NULL,
    close_hour INTEGER NOT NULL,
    PRIMARY KEY (room_id, weekday)
);

-- +goose Down
DROP TABLE room_hours;
DROP INDEX rooms_name_key_live;
DROP TABLE rooms;
