-- +goose Up
CREATE TABLE accounts (
 id INTEGER PRIMARY KEY,
 email TEXT NOT NULL UNIQUE CHECK(length(email) BETWEEN 3 AND 254 AND email=lower(email)),
 role TEXT NOT NULL CHECK(role IN ('member','admin')),
 salt BLOB NOT NULL CHECK(length(salt)=16),
 digest BLOB NOT NULL CHECK(length(digest)=32),
 iterations INTEGER NOT NULL CHECK(iterations>0)
) STRICT;
CREATE UNIQUE INDEX one_admin ON accounts(role) WHERE role='admin';

-- +goose Down
DROP TABLE accounts;
