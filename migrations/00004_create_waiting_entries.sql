-- +goose Up
CREATE TABLE waiting_entries (
    id TEXT PRIMARY KEY,
    room_id TEXT NOT NULL REFERENCES rooms (id),
    account_id TEXT NOT NULL REFERENCES accounts (id),
    start_at INTEGER NOT NULL,
    joined_at INTEGER NOT NULL,
    ended_at INTEGER,
    state TEXT NOT NULL CHECK (state IN ('waiting', 'promoted', 'withdrawn', 'dropped', 'expired'))
);

CREATE UNIQUE INDEX waiting_entries_one_waiting_per_slot ON waiting_entries (account_id, room_id, start_at) WHERE state = 'waiting';

CREATE INDEX waiting_entries_room_start ON waiting_entries (room_id, start_at);

-- +goose Down
DROP INDEX waiting_entries_room_start;
DROP INDEX waiting_entries_one_waiting_per_slot;
DROP TABLE waiting_entries;
