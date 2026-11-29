CREATE TABLE comments (
    id TEXT PRIMARY KEY,
    ticket_id TEXT NOT NULL REFERENCES tickets (id),
    author_id TEXT NOT NULL REFERENCES accounts (id),
    author_role TEXT NOT NULL CHECK (author_role IN ('customer', 'agent')),
    body TEXT NOT NULL,
    created_at TEXT NOT NULL
);

CREATE INDEX comments_ticket_id_id ON comments (ticket_id, id);
