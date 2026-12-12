-- +goose Up
CREATE TABLE settings (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    time_zone TEXT NOT NULL
) STRICT;

-- +goose Down
DROP TABLE settings;
