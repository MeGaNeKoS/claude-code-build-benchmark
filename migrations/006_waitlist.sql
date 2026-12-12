-- +goose Up
CREATE TABLE waitlist (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 owner_id INTEGER NOT NULL REFERENCES accounts(id),
 room_id INTEGER NOT NULL REFERENCES rooms(id),
 start INTEGER NOT NULL,
 UNIQUE(owner_id,room_id,start)
) STRICT;
CREATE INDEX queue_order ON waitlist(room_id,start,id);
CREATE INDEX personal_waits ON waitlist(owner_id,start);
CREATE INDEX personal_queue ON waitlist(owner_id,id);
CREATE INDEX wait_expiry ON waitlist(start);

-- +goose Down
DROP TABLE waitlist;
