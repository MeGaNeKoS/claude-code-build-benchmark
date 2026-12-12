CREATE TABLE accounts (
    id TEXT NOT NULL PRIMARY KEY CHECK (
        length(id) = 36
        AND id GLOB '????????-????-????-????-????????????'
        AND substr(id, 15, 1) = '4'
        AND substr(id, 20, 1) GLOB '[89ab]'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
    ),
    email TEXT NOT NULL COLLATE NOCASE UNIQUE CHECK (
        length(email) BETWEEN 1 AND 254
        AND email = lower(email)
        AND email NOT GLOB '*[^ -~]*'
    ),
    role TEXT NOT NULL CHECK (role IN ('customer', 'agent')),
    password_hash TEXT NOT NULL,
    created_at_ms INTEGER NOT NULL CHECK (created_at_ms >= 0)
) STRICT;

CREATE UNIQUE INDEX accounts_single_agent_idx
    ON accounts (role)
    WHERE role = 'agent';

CREATE TABLE sessions (
    token_digest BLOB NOT NULL PRIMARY KEY CHECK (length(token_digest) = 32),
    account_id TEXT NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    issued_at_ms INTEGER NOT NULL CHECK (issued_at_ms >= 0),
    expires_at_ms INTEGER NOT NULL CHECK (expires_at_ms > issued_at_ms)
) STRICT;

CREATE INDEX sessions_expiry_idx ON sessions (expires_at_ms);
CREATE INDEX sessions_account_issue_idx ON sessions (account_id, issued_at_ms);

CREATE TABLE tickets (
    sequence INTEGER PRIMARY KEY,
    id TEXT NOT NULL UNIQUE CHECK (
        length(id) = 36
        AND id GLOB '????????-????-????-????-????????????'
        AND substr(id, 15, 1) = '4'
        AND substr(id, 20, 1) GLOB '[89ab]'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
    ),
    owner_id TEXT NOT NULL REFERENCES accounts (id),
    title TEXT NOT NULL CHECK (length(title) BETWEEN 1 AND 200),
    description TEXT NOT NULL CHECK (length(description) BETWEEN 1 AND 10000),
    status TEXT NOT NULL CHECK (status IN ('open', 'in_progress', 'resolved')),
    assignee_id TEXT REFERENCES accounts (id),
    created_at_ms INTEGER NOT NULL CHECK (created_at_ms >= 0),
    updated_at_ms INTEGER NOT NULL CHECK (updated_at_ms >= created_at_ms),
    resolved_at_ms INTEGER CHECK (resolved_at_ms IS NULL OR resolved_at_ms >= created_at_ms),
    creation_key TEXT NOT NULL CHECK (
        length(creation_key) = 36
        AND creation_key GLOB '????????-????-????-????-????????????'
        AND substr(creation_key, 15, 1) = '4'
        AND substr(creation_key, 20, 1) GLOB '[89ab]'
        AND length(replace(creation_key, '-', '')) = 32
        AND replace(creation_key, '-', '') NOT GLOB '*[^0-9a-f]*'
    ),
    UNIQUE (owner_id, creation_key),
    CHECK (
        (status = 'open' AND assignee_id IS NULL AND resolved_at_ms IS NULL)
        OR (status = 'in_progress' AND assignee_id IS NOT NULL AND resolved_at_ms IS NULL)
        OR (status = 'resolved' AND assignee_id IS NOT NULL AND resolved_at_ms IS NOT NULL)
    )
) STRICT;

CREATE INDEX tickets_owner_sequence_idx ON tickets (owner_id, sequence);

CREATE TABLE comments (
    sequence INTEGER PRIMARY KEY,
    id TEXT NOT NULL UNIQUE CHECK (
        length(id) = 36
        AND id GLOB '????????-????-????-????-????????????'
        AND substr(id, 15, 1) = '4'
        AND substr(id, 20, 1) GLOB '[89ab]'
        AND length(replace(id, '-', '')) = 32
        AND replace(id, '-', '') NOT GLOB '*[^0-9a-f]*'
    ),
    ticket_id TEXT NOT NULL REFERENCES tickets (id),
    author_id TEXT NOT NULL REFERENCES accounts (id),
    body TEXT NOT NULL CHECK (length(body) BETWEEN 1 AND 4000),
    created_at_ms INTEGER NOT NULL CHECK (created_at_ms >= 0),
    idempotency_key TEXT NOT NULL CHECK (
        length(idempotency_key) = 36
        AND idempotency_key GLOB '????????-????-????-????-????????????'
        AND substr(idempotency_key, 15, 1) = '4'
        AND substr(idempotency_key, 20, 1) GLOB '[89ab]'
        AND length(replace(idempotency_key, '-', '')) = 32
        AND replace(idempotency_key, '-', '') NOT GLOB '*[^0-9a-f]*'
    ),
    UNIQUE (ticket_id, author_id, idempotency_key)
) STRICT;

CREATE INDEX comments_ticket_sequence_idx ON comments (ticket_id, sequence);
