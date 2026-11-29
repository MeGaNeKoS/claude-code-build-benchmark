-- +goose Up
CREATE TABLE waitlist_entries (
    id INTEGER PRIMARY KEY,
    room_id INTEGER NOT NULL REFERENCES rooms(id),
    account_id INTEGER NOT NULL REFERENCES accounts(id),
    slot_start INTEGER NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('waiting', 'promoted', 'skipped')),
    joined_at INTEGER NOT NULL
);

CREATE UNIQUE INDEX waitlist_entries_one_waiting_per_person_room_slot ON waitlist_entries (room_id, slot_start, account_id) WHERE status = 'waiting';

CREATE INDEX waitlist_entries_room_slot_status_joined ON waitlist_entries (room_id, slot_start, status, joined_at);

-- +goose Down
DROP INDEX waitlist_entries_room_slot_status_joined;
DROP INDEX waitlist_entries_one_waiting_per_person_room_slot;
DROP TABLE waitlist_entries;
