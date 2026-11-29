CREATE TABLE tickets (
    id TEXT PRIMARY KEY,
    opened_by TEXT NOT NULL REFERENCES accounts (id),
    assigned_to TEXT REFERENCES accounts (id),
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('open', 'in_progress', 'resolved', 'closed')),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    resolved_at TEXT,
    closed_at TEXT
);

CREATE INDEX tickets_opened_by_id ON tickets (opened_by, id);
CREATE INDEX tickets_status_resolved_at ON tickets (status, resolved_at);
