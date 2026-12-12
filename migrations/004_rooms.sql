-- +goose Up
CREATE TABLE rooms (
 id INTEGER PRIMARY KEY,
 name TEXT NOT NULL UNIQUE CHECK(length(name) BETWEEN 1 AND 100),
 capacity INTEGER NOT NULL CHECK(capacity>0),
 deleted_ns INTEGER
) STRICT;
CREATE TABLE opening_hours (
 room_id INTEGER NOT NULL REFERENCES rooms(id),
 weekday INTEGER NOT NULL CHECK(weekday BETWEEN 1 AND 7),
 start INTEGER NOT NULL CHECK(start>=0),
 end INTEGER NOT NULL CHECK(end<=24 AND end>start),
 PRIMARY KEY(room_id,weekday,start)
) STRICT;

-- +goose Down
DROP TABLE opening_hours;
DROP TABLE rooms;
