-- +goose Up
CREATE TABLE sign_in_failures (
    id INTEGER PRIMARY KEY,
    email TEXT NOT NULL,
    failed_at INTEGER NOT NULL
);

CREATE INDEX sign_in_failures_email_failed_at ON sign_in_failures (email, failed_at);

-- +goose Down
DROP INDEX sign_in_failures_email_failed_at;
DROP TABLE sign_in_failures;
