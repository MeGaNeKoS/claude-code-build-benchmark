-- +goose Up
CREATE TABLE accounts (
    id INTEGER PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('person', 'admin')),
    created_at INTEGER NOT NULL
);

-- +goose Down
DROP TABLE accounts;
