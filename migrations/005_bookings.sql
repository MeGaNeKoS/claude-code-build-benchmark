-- +goose Up
CREATE TABLE bookings (
 id INTEGER PRIMARY KEY,
 owner_id INTEGER NOT NULL REFERENCES accounts(id),
 room_id INTEGER NOT NULL REFERENCES rooms(id),
 start INTEGER NOT NULL,
 created_ns INTEGER NOT NULL,
 status TEXT NOT NULL CHECK(status IN ('confirmed','cancelled')),
 cancelled_ns INTEGER,
 CHECK((status='cancelled')=(cancelled_ns IS NOT NULL))
) STRICT;
CREATE UNIQUE INDEX confirmed_owner ON bookings(owner_id,start) WHERE status='confirmed';
CREATE INDEX room_occupancy ON bookings(room_id,start,status);
CREATE INDEX owner_hours ON bookings(owner_id,start);
CREATE INDEX personal_bookings ON bookings(owner_id,id);
CREATE INDEX export_range ON bookings(start,room_id,id);

-- +goose Down
DROP TABLE bookings;
