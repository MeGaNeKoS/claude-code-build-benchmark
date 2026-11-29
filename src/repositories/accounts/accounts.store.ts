import type { DatabaseConnection } from "../../infrastructure/database/database.js";
import type {
  Credentials,
  Email,
  NewSession,
  Role,
  SessionStore,
  StoredSession,
  UserStore,
} from "../../services/accounts/accounts.types.js";

const SINGLE_ROW = 1;
const UNIQUE_VIOLATION_CODE = "SQLITE_CONSTRAINT_UNIQUE";
const EMAIL_UNIQUE_VIOLATION_MESSAGE = "UNIQUE constraint failed: users.email";

type UserRow = {
  id: string;
  email: string;
  role: Role;
  created_at: number;
  password_hash: string;
};

type SessionRow = {
  user_id: string;
  role: Role;
  expires_at: number;
};

export function createAccountsStore(db: DatabaseConnection): UserStore & SessionStore {
  const insertUserStatement = db.prepare(
    "INSERT INTO users (id, email, password_hash, role, created_at) VALUES (@id, @email, @passwordHash, @role, @createdAt)",
  );
  const findUserStatement = db.prepare<[string], UserRow>(
    "SELECT id, email, role, created_at, password_hash FROM users WHERE email = ?",
  );
  const updatePasswordHashStatement = db.prepare(
    "UPDATE users SET password_hash = @passwordHash WHERE id = @userId",
  );
  const insertSessionStatement = db.prepare(
    "INSERT INTO sessions (token_hash, user_id, created_at, expires_at) VALUES (@tokenHash, @userId, @createdAt, @expiresAt)",
  );
  const findSessionStatement = db.prepare<[string], SessionRow>(
    "SELECT users.id AS user_id, users.role, sessions.expires_at FROM sessions JOIN users ON users.id = sessions.user_id WHERE sessions.token_hash = ?",
  );
  const deleteExpiredSessionsStatement = db.prepare<{ nowMilliseconds: number }>(
    "DELETE FROM sessions WHERE expires_at <= @nowMilliseconds",
  );
  return {
    deleteSessionsExpiredBy: (nowMilliseconds) =>
      deleteExpiredSessionsStatement.run({ nowMilliseconds }).changes,
    insertUser: (record) => {
      try {
        insertUserStatement.run(record);
        return "inserted";
      } catch (error) {
        if (isEmailUniqueViolation(error)) {
          return "email_taken";
        }
        throw error;
      }
    },
    findCredentialsByEmail: (email) => {
      const row = findUserStatement.get(email);
      return row === undefined ? undefined : credentialsFromRow(row);
    },
    updatePasswordHash: (userId, passwordHash) => {
      const result = updatePasswordHashStatement.run({ userId, passwordHash });
      if (result.changes !== SINGLE_ROW) {
        throw new Error(`expected one user row to update for id ${userId}, updated ${result.changes}`);
      }
    },
    insertSession: (record: NewSession) => {
      insertSessionStatement.run(record);
    },
    findSessionByTokenHash: (tokenHash) => {
      const row = findSessionStatement.get(tokenHash);
      return row === undefined ? undefined : storedSessionFromRow(row);
    },
  };
}

function storedSessionFromRow(row: SessionRow): StoredSession {
  return { userId: row.user_id, role: row.role, expiresAt: row.expires_at };
}

function credentialsFromRow(row: UserRow): Credentials {
  return {
    user: {
      id: row.id,
      email: row.email as Email,
      role: row.role,
      createdAt: row.created_at,
    },
    passwordHash: row.password_hash,
  };
}

function isEmailUniqueViolation(error: unknown): boolean {
  return (
    error instanceof Error &&
    "code" in error &&
    error.code === UNIQUE_VIOLATION_CODE &&
    error.message === EMAIL_UNIQUE_VIOLATION_MESSAGE
  );
}
