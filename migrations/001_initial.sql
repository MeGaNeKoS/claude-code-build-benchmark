CREATE TABLE accounts (
  id TEXT PRIMARY KEY,
  email TEXT NOT NULL UNIQUE,
  password_digest TEXT NOT NULL,
  role TEXT NOT NULL CHECK (role IN ('customer', 'agent')),
  created_at INTEGER NOT NULL
) STRICT;

CREATE TABLE sessions (
  id TEXT PRIMARY KEY,
  account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  token_digest TEXT NOT NULL UNIQUE,
  expires_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL
) STRICT;

CREATE INDEX sessions_account_expiry ON sessions(account_id, expires_at);
CREATE INDEX sessions_expiry ON sessions(expires_at);

CREATE TABLE auth_rate_limits (
  scope TEXT NOT NULL,
  subject TEXT NOT NULL,
  window_start INTEGER NOT NULL,
  attempts INTEGER NOT NULL CHECK (attempts >= 0),
  PRIMARY KEY (scope, subject, window_start)
) STRICT;

CREATE INDEX auth_rate_limits_window ON auth_rate_limits(window_start);

CREATE TABLE tickets (
  id TEXT PRIMARY KEY,
  title TEXT NOT NULL,
  description TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('open', 'in_progress', 'resolved', 'closed')),
  owner_id TEXT NOT NULL REFERENCES accounts(id),
  assignee_id TEXT REFERENCES accounts(id),
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  resolved_at INTEGER,
  reopen_until INTEGER,
  closed_at INTEGER,
  CHECK ((status = 'open' AND assignee_id IS NULL AND resolved_at IS NULL AND reopen_until IS NULL AND closed_at IS NULL) OR
         (status = 'in_progress' AND assignee_id IS NOT NULL AND resolved_at IS NULL AND reopen_until IS NULL AND closed_at IS NULL) OR
         (status = 'resolved' AND assignee_id IS NOT NULL AND resolved_at IS NOT NULL AND reopen_until IS NOT NULL AND closed_at IS NULL) OR
         (status = 'closed' AND assignee_id IS NOT NULL AND resolved_at IS NOT NULL AND reopen_until IS NOT NULL AND closed_at IS NOT NULL))
) STRICT;

CREATE INDEX tickets_owner_created ON tickets(owner_id, created_at DESC, id DESC);
CREATE INDEX tickets_created ON tickets(created_at DESC, id DESC);
CREATE INDEX tickets_resolved ON tickets(resolved_at) WHERE status = 'resolved';

CREATE TABLE comments (
  id TEXT PRIMARY KEY,
  ticket_id TEXT NOT NULL REFERENCES tickets(id) ON DELETE CASCADE,
  author_id TEXT NOT NULL REFERENCES accounts(id),
  body TEXT NOT NULL,
  created_at INTEGER NOT NULL
) STRICT;

CREATE INDEX comments_ticket_created ON comments(ticket_id, created_at, id);
