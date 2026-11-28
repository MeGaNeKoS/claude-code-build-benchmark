-- +goose Up
CREATE TABLE accounts (
    id TEXT PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    role TEXT NOT NULL CHECK (role IN ('member', 'admin')),
    password_hash TEXT NOT NULL,
    created_at INTEGER NOT NULL
);

CREATE TABLE sessions (
    token_hash BLOB PRIMARY KEY,
    account_id TEXT NOT NULL REFERENCES accounts (id),
    expires_at INTEGER NOT NULL
);

CREATE TABLE sign_in_failures (
    email TEXT NOT NULL,
    failed_at INTEGER NOT NULL
);

CREATE INDEX sign_in_failures_email_failed_at ON sign_in_failures (email, failed_at);

-- +goose Down
DROP INDEX sign_in_failures_email_failed_at;
DROP TABLE sign_in_failures;
DROP TABLE sessions;
DROP TABLE accounts;
