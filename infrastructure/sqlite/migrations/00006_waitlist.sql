-- +goose Up
CREATE TABLE waitlist (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    room_id INTEGER NOT NULL REFERENCES rooms(id),
    account_id INTEGER NOT NULL REFERENCES accounts(id),
    starts_at INTEGER NOT NULL,
    UNIQUE (room_id, starts_at, account_id)
) STRICT;
CREATE INDEX waitlist_slot_fifo ON waitlist (room_id, starts_at, id);
CREATE INDEX waitlist_account_start ON waitlist (account_id, starts_at, id);
CREATE INDEX waitlist_expiry ON waitlist (starts_at);

-- +goose Down
DROP TABLE waitlist;
