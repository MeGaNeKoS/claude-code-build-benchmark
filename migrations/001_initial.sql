BEGIN IMMEDIATE;

CREATE TABLE accounts (id TEXT PRIMARY KEY, email TEXT NOT NULL, role TEXT NOT NULL CHECK (role IN ('customer','agent')), password_hash TEXT NOT NULL, created_at INTEGER NOT NULL CHECK (created_at >= 0));
CREATE UNIQUE INDEX accounts_email_unique ON accounts(email);
CREATE UNIQUE INDEX accounts_singleton_agent ON accounts(role) WHERE role = 'agent';
CREATE TABLE sessions (token_digest TEXT PRIMARY KEY, account_id TEXT NOT NULL REFERENCES accounts(id), expires_at INTEGER NOT NULL CHECK (expires_at >= 0));
CREATE INDEX sessions_account_idx ON sessions(account_id);
CREATE INDEX sessions_expiry_idx ON sessions(expires_at);
CREATE TABLE tickets (id TEXT PRIMARY KEY, owner_id TEXT NOT NULL REFERENCES accounts(id), assignee_id TEXT REFERENCES accounts(id), title TEXT NOT NULL, description TEXT NOT NULL, status TEXT NOT NULL CHECK (status IN ('open','in_progress','resolved','closed')), created_at INTEGER NOT NULL CHECK (created_at >= 0), updated_at INTEGER NOT NULL CHECK (updated_at >= 0), resolved_at INTEGER CHECK (resolved_at >= 0), closed_at INTEGER CHECK (closed_at >= 0), creation_key TEXT NOT NULL, CHECK ((status = 'open' AND assignee_id IS NULL AND resolved_at IS NULL AND closed_at IS NULL) OR (status = 'in_progress' AND assignee_id IS NOT NULL AND resolved_at IS NULL AND closed_at IS NULL) OR (status = 'resolved' AND assignee_id IS NOT NULL AND resolved_at IS NOT NULL AND closed_at IS NULL) OR (status = 'closed' AND assignee_id IS NULL AND resolved_at IS NULL AND closed_at IS NOT NULL)));
CREATE UNIQUE INDEX tickets_owner_key_unique ON tickets(owner_id, creation_key);
CREATE INDEX tickets_created_idx ON tickets(created_at DESC, id DESC);
CREATE INDEX tickets_owner_created_idx ON tickets(owner_id, created_at DESC, id DESC);
CREATE INDEX tickets_resolved_due_idx ON tickets(resolved_at) WHERE status = 'resolved';
CREATE TABLE comments (id TEXT PRIMARY KEY, ticket_id TEXT NOT NULL REFERENCES tickets(id), author_id TEXT NOT NULL REFERENCES accounts(id), body TEXT NOT NULL, created_at INTEGER NOT NULL CHECK (created_at >= 0), creation_key TEXT NOT NULL);
CREATE UNIQUE INDEX comments_author_key_unique ON comments(author_id, creation_key);
CREATE INDEX comments_ticket_created_idx ON comments(ticket_id, created_at, id);
PRAGMA user_version = 1;


COMMIT;

