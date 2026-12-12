-- +goose Up
CREATE TABLE accounts (
    id INTEGER PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    role TEXT NOT NULL CHECK (role IN ('member', 'admin')),
    password_algorithm TEXT NOT NULL,
    password_rounds INTEGER NOT NULL CHECK (password_rounds > 0),
    password_salt BLOB NOT NULL,
    password_digest BLOB NOT NULL
) STRICT;
CREATE UNIQUE INDEX accounts_one_admin ON accounts (role) WHERE role = 'admin';

-- +goose Down
DROP TABLE accounts;
