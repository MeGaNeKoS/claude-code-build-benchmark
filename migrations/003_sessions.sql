-- +goose Up
CREATE TABLE sessions (
 digest BLOB PRIMARY KEY CHECK(length(digest)=32),
 account_id INTEGER NOT NULL REFERENCES accounts(id),
 expires_ns INTEGER NOT NULL
) STRICT;
CREATE INDEX session_expiry ON sessions(expires_ns);
CREATE INDEX account_sessions ON sessions(account_id);
CREATE TABLE sign_in_failures (
 email TEXT NOT NULL,
 failed_ns INTEGER NOT NULL
) STRICT;
CREATE INDEX failures_by_email ON sign_in_failures(email,failed_ns);
CREATE INDEX failures_by_time ON sign_in_failures(failed_ns);

-- +goose Down
DROP TABLE sign_in_failures;
DROP TABLE sessions;
