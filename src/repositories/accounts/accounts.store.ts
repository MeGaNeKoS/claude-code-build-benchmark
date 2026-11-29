import type { DatabaseConnection } from "../../infrastructure/database/database.js";
import type { UserStore } from "../../services/accounts/accounts.types.js";

const UNIQUE_VIOLATION_CODE = "SQLITE_CONSTRAINT_UNIQUE";
const EMAIL_UNIQUE_VIOLATION_MESSAGE = "UNIQUE constraint failed: users.email";

export function createAccountsStore(db: DatabaseConnection): UserStore {
  const insertStatement = db.prepare(
    "INSERT INTO users (id, email, password_hash, role, created_at) VALUES (@id, @email, @passwordHash, @role, @createdAt)",
  );
  return {
    insertUser: (record) => {
      try {
        insertStatement.run(record);
        return "inserted";
      } catch (error) {
        if (isEmailUniqueViolation(error)) {
          return "email_taken";
        }
        throw error;
      }
    },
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
