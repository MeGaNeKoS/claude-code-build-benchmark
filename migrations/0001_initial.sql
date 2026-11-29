CREATE TABLE users (
  id TEXT PRIMARY KEY NOT NULL,
  email TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  role TEXT NOT NULL CHECK (role IN ('customer', 'agent')),
  created_at INTEGER NOT NULL
);

CREATE TABLE sessions (
  token_hash TEXT PRIMARY KEY NOT NULL,
  user_id TEXT NOT NULL REFERENCES users (id),
  created_at INTEGER NOT NULL,
  expires_at INTEGER NOT NULL
);

CREATE INDEX sessions_expires_at ON sessions (expires_at);

CREATE TABLE tickets (
  id TEXT PRIMARY KEY NOT NULL,
  owner_id TEXT NOT NULL REFERENCES users (id),
  title TEXT NOT NULL,
  description TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('open', 'in_progress', 'resolved', 'closed')),
  assignee_id TEXT REFERENCES users (id),
  resolved_at INTEGER,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  CHECK (assignee_id IS NULL OR status IN ('in_progress', 'resolved', 'closed')),
  CHECK (resolved_at IS NULL OR status IN ('resolved', 'closed'))
);

CREATE INDEX tickets_owner_created_id ON tickets (owner_id, created_at, id);
CREATE INDEX tickets_created_id ON tickets (created_at, id);
CREATE INDEX tickets_status_resolved_at ON tickets (status, resolved_at);

CREATE TABLE comments (
  id TEXT PRIMARY KEY NOT NULL,
  ticket_id TEXT NOT NULL REFERENCES tickets (id),
  author_id TEXT NOT NULL REFERENCES users (id),
  author_role TEXT NOT NULL CHECK (author_role IN ('customer', 'agent')),
  body TEXT NOT NULL,
  created_at INTEGER NOT NULL
);

CREATE INDEX comments_ticket_created ON comments (ticket_id, created_at);
