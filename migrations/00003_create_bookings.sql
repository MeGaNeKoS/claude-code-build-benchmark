-- +goose Up
CREATE TABLE bookings (
    id TEXT PRIMARY KEY,
    room_id TEXT NOT NULL REFERENCES rooms (id),
    account_id TEXT NOT NULL REFERENCES accounts (id),
    start_at INTEGER NOT NULL,
    state TEXT NOT NULL CHECK (state IN ('confirmed', 'cancelled')),
    created_at INTEGER NOT NULL,
    cancelled_at INTEGER
);

CREATE UNIQUE INDEX bookings_one_confirmed_hour ON bookings (account_id, start_at) WHERE state = 'confirmed';

CREATE INDEX bookings_room_start ON bookings (room_id, start_at);

-- +goose Down
DROP INDEX bookings_room_start;
DROP INDEX bookings_one_confirmed_hour;
DROP TABLE bookings;
