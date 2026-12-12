-- +goose Up
CREATE TABLE rooms (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    capacity INTEGER NOT NULL CHECK (capacity > 0),
    deleted_at INTEGER
) STRICT;
CREATE UNIQUE INDEX rooms_active_name ON rooms (name) WHERE deleted_at IS NULL;

CREATE TABLE opening_ranges (
    room_id INTEGER NOT NULL REFERENCES rooms(id),
    weekday INTEGER NOT NULL CHECK (weekday BETWEEN 0 AND 6),
    opens INTEGER NOT NULL,
    closes INTEGER NOT NULL,
    PRIMARY KEY (room_id, weekday, opens),
    CHECK (0 <= opens AND opens < closes AND closes <= 24)
) STRICT;

-- +goose Down
DROP TABLE opening_ranges;
DROP TABLE rooms;
