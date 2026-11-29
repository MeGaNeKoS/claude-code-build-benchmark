-- +goose Up
CREATE TABLE waitlist_entries (
    id INTEGER PRIMARY KEY,
    room_id INTEGER NOT NULL REFERENCES rooms(id),
    account_id INTEGER NOT NULL REFERENCES accounts(id),
    slot_start INTEGER NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('waiting','promoted','skipped','expired')),
    created_at INTEGER NOT NULL,
    ended_at INTEGER,
    CHECK ((status = 'waiting') = (ended_at IS NULL))
);

CREATE INDEX waitlist_entries_room_slot_status ON waitlist_entries (room_id, slot_start, status, created_at, id);

CREATE UNIQUE INDEX waitlist_entries_waiting_account_room_slot ON waitlist_entries (account_id, room_id, slot_start) WHERE status = 'waiting';

-- +goose Down
DROP INDEX waitlist_entries_waiting_account_room_slot;
DROP INDEX waitlist_entries_room_slot_status;
DROP TABLE waitlist_entries;
