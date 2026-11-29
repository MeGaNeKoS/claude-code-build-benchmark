-- +goose Up
CREATE TABLE waitlist_entries (
    id INTEGER PRIMARY KEY,
    room_id INTEGER NOT NULL REFERENCES rooms (id),
    user_id INTEGER NOT NULL REFERENCES users (id),
    slot_start INTEGER NOT NULL,
    joined_at INTEGER NOT NULL
);

CREATE UNIQUE INDEX waitlist_entries_user_room_slot ON waitlist_entries (user_id, room_id, slot_start);

CREATE INDEX waitlist_entries_room_slot_order ON waitlist_entries (room_id, slot_start, joined_at, id);

-- +goose Down
DROP INDEX waitlist_entries_room_slot_order;
DROP INDEX waitlist_entries_user_room_slot;
DROP TABLE waitlist_entries;
