-- +goose Up
CREATE TABLE bookings (
    id INTEGER PRIMARY KEY,
    room_id INTEGER NOT NULL REFERENCES rooms(id),
    account_id INTEGER NOT NULL REFERENCES accounts(id),
    starts_at INTEGER NOT NULL,
    ends_at INTEGER NOT NULL CHECK (ends_at = starts_at + 3600),
    created_at INTEGER NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('confirmed', 'cancelled')),
    cancelled_at INTEGER,
    CHECK ((status = 'cancelled') = (cancelled_at IS NOT NULL))
) STRICT;
CREATE UNIQUE INDEX bookings_account_confirmed_start ON bookings (account_id, starts_at) WHERE status = 'confirmed';
CREATE INDEX bookings_room_start ON bookings (room_id, starts_at);
CREATE INDEX bookings_account_history ON bookings (account_id, starts_at);
CREATE INDEX bookings_start_id ON bookings (starts_at, id);

-- +goose Down
DROP TABLE bookings;
