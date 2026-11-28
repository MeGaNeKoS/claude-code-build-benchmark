-- +goose Up
CREATE TABLE rooms (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    name_key TEXT NOT NULL,
    capacity INTEGER NOT NULL CHECK (capacity BETWEEN 1 AND 500),
    opening_hours TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    deleted_at INTEGER
);

CREATE UNIQUE INDEX rooms_name_key_live ON rooms (name_key) WHERE deleted_at IS NULL;

-- +goose Down
DROP INDEX rooms_name_key_live;
DROP TABLE rooms;
