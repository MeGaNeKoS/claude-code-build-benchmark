-- +goose Up
CREATE TABLE sessions (
    token_digest BLOB PRIMARY KEY CHECK (length(token_digest) = 32),
    account_id INTEGER NOT NULL REFERENCES accounts(id),
    expires_at INTEGER NOT NULL,
    revoked_at INTEGER
) STRICT;
CREATE INDEX sessions_account ON sessions (account_id);

CREATE TABLE sign_in_failures (
    id INTEGER PRIMARY KEY,
    email TEXT NOT NULL,
    failed_at INTEGER NOT NULL
) STRICT;
CREATE INDEX sign_in_failures_email_at ON sign_in_failures (email, failed_at);
CREATE INDEX sign_in_failures_at ON sign_in_failures (failed_at);

-- +goose Down
DROP TABLE sign_in_failures;
DROP TABLE sessions;
