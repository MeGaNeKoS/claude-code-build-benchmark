-- +goose Up
CREATE TABLE bookings (
    id INTEGER PRIMARY KEY,
    room_id INTEGER NOT NULL REFERENCES rooms(id),
    account_id INTEGER NOT NULL REFERENCES accounts(id),
    slot_start INTEGER NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('confirmed','cancelled')),
    created_at INTEGER NOT NULL,
    cancelled_at INTEGER,
    CHECK ((status = 'cancelled') = (cancelled_at IS NOT NULL))
);

CREATE INDEX bookings_room_slot_status ON bookings (room_id, slot_start, status);

CREATE UNIQUE INDEX bookings_confirmed_account_slot ON bookings (account_id, slot_start) WHERE status = 'confirmed';

-- +goose Down
DROP INDEX bookings_confirmed_account_slot;
DROP INDEX bookings_room_slot_status;
DROP TABLE bookings;
