-- +goose Up
CREATE TABLE bookings (
    id INTEGER PRIMARY KEY,
    room_id INTEGER NOT NULL REFERENCES rooms (id),
    user_id INTEGER NOT NULL REFERENCES users (id),
    slot_start INTEGER NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('confirmed', 'cancelled')),
    created_at INTEGER NOT NULL,
    cancelled_at INTEGER
);

CREATE INDEX bookings_room_slot ON bookings (room_id, slot_start);

CREATE UNIQUE INDEX bookings_user_slot_confirmed ON bookings (user_id, slot_start) WHERE status = 'confirmed';

-- +goose Down
DROP INDEX bookings_user_slot_confirmed;
DROP INDEX bookings_room_slot;
DROP TABLE bookings;
