-- +goose Up
CREATE TABLE bookings (
    id INTEGER PRIMARY KEY,
    room_id INTEGER NOT NULL REFERENCES rooms(id),
    account_id INTEGER NOT NULL REFERENCES accounts(id),
    slot_start INTEGER NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('confirmed', 'cancelled')),
    created_at INTEGER NOT NULL,
    cancelled_at INTEGER,
    CHECK ((status = 'cancelled') = (cancelled_at IS NOT NULL))
);

CREATE UNIQUE INDEX bookings_one_confirmed_per_person_slot ON bookings (account_id, slot_start) WHERE status = 'confirmed';

CREATE INDEX bookings_room_slot_status ON bookings (room_id, slot_start, status);

-- +goose Down
DROP INDEX bookings_room_slot_status;
DROP INDEX bookings_one_confirmed_per_person_slot;
DROP TABLE bookings;
