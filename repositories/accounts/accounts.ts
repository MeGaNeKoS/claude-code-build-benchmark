import { DatabaseSync } from "node:sqlite"
import { isSQLiteBusyError } from "../../infrastructure/sqlite/errors.js"
import { AccountError } from "../../services/accounts/errors.js"
import type { Account, AccountRole, Actor } from "../../services/accounts/model.js"
import type { AccountRepository, AuthQuota } from "../../services/accounts/ports.js"

const AUTH_WINDOW_MS = 900000
const IP_ATTEMPT_LIMIT = 30
const EMAIL_ATTEMPT_LIMIT = 10

export function createAccountsRepository(database: DatabaseSync): AccountRepository {
  function consumeAuthQuota(quota: AuthQuota): boolean {
    return withAccountStorage(() => consumeQuota(quota))
  }

  function consumeQuota(quota: AuthQuota): boolean {
    const windowStart = Math.floor(quota.now / AUTH_WINDOW_MS) * AUTH_WINDOW_MS
    database.exec("BEGIN IMMEDIATE")
    try {
      const ipAttempts = readAttempts("ip", quota.ipAddress, windowStart)
      const emailAttempts = readAttempts("email", quota.email, windowStart)
      if (ipAttempts >= IP_ATTEMPT_LIMIT || emailAttempts >= EMAIL_ATTEMPT_LIMIT) {
        database.exec("ROLLBACK")
        return false
      }
      incrementAttempts("ip", quota.ipAddress, windowStart)
      incrementAttempts("email", quota.email, windowStart)
      database.exec("COMMIT")
      return true
    } catch (error) {
      database.exec("ROLLBACK")
      throw error
    }
  }

  function createCustomer(account: Account, reservedEmail: string): void {
    withAccountStorage(() => database.prepare("INSERT INTO accounts(id, email, password_digest, role, created_at) SELECT ?, ?, ?, 'customer', ? WHERE ? <> ? ON CONFLICT(email) DO NOTHING")
      .run(account.id, account.email, account.passwordDigest, account.createdAt, account.email, reservedEmail))
  }

  function findByEmail(email: string): Account | null {
    return withAccountStorage(() => {
      const row = database.prepare("SELECT id, email, password_digest, role, created_at FROM accounts WHERE email = ?").get(email)
      return row === undefined ? null : decodeAccount(row)
    })
  }

  function findAgent(): Account | null {
    return withAccountStorage(() => {
      const row = database.prepare("SELECT id, email, password_digest, role, created_at FROM accounts WHERE role = 'agent'").get()
      return row === undefined ? null : decodeAccount(row)
    })
  }

  function saveAgent(account: Account, passwordUnchanged: boolean): void {
    withAccountStorage(() => saveAgentTransaction(account, passwordUnchanged))
  }

  function saveAgentTransaction(account: Account, passwordUnchanged: boolean): void {
    database.exec("BEGIN IMMEDIATE")
    try {
      const storedAgent = database.prepare("SELECT id, email FROM accounts WHERE role = 'agent'").get()
      const emailOwner = database.prepare("SELECT id, role FROM accounts WHERE email = ?").get(account.email)
      if (storedAgent !== undefined && readString(storedAgent, "email") !== account.email) throw new Error("configured agent does not match stored agent")
      if (emailOwner !== undefined && readString(emailOwner, "role") !== "agent") throw new Error("configured agent email belongs to a customer")
      if (!storedAgent) {
        database.prepare("INSERT INTO accounts(id, email, password_digest, role, created_at) VALUES (?, ?, ?, 'agent', ?)").run(account.id, account.email, account.passwordDigest, account.createdAt)
      } else if (!passwordUnchanged) {
        const storedAgentId = readString(storedAgent, "id")
        database.prepare("UPDATE accounts SET password_digest = ? WHERE id = ?").run(account.passwordDigest, storedAgentId)
        database.prepare("DELETE FROM sessions WHERE account_id = ?").run(storedAgentId)
      }
      database.exec("COMMIT")
    } catch (error) {
      database.exec("ROLLBACK")
      throw error
    }
  }

  function createSession(sessionId: string, accountId: string, tokenDigest: string, expiresAt: number, createdAt: number): void {
    withAccountStorage(() => database.prepare("INSERT INTO sessions(id, account_id, token_digest, expires_at, created_at) VALUES (?, ?, ?, ?, ?)")
      .run(sessionId, accountId, tokenDigest, expiresAt, createdAt))
  }

  function findSession(tokenDigest: string, now: number): Actor | null {
    return withAccountStorage(() => {
      const row = database.prepare("SELECT accounts.id, accounts.role FROM sessions JOIN accounts ON accounts.id = sessions.account_id WHERE sessions.token_digest = ? AND sessions.expires_at > ?")
        .get(tokenDigest, now)
      return row === undefined ? null : { accountId: readString(row, "id"), role: decodeRole(readString(row, "role")) }
    })
  }

  function revokeSession(tokenDigest: string): void {
    withAccountStorage(() => database.prepare("DELETE FROM sessions WHERE token_digest = ?").run(tokenDigest))
  }

  function pruneExpired(now: number, batchSize: number): { sessions: number; quotas: number } {
    return withAccountStorage(() => pruneAccountRecords(now, batchSize))
  }

  function pruneAccountRecords(now: number, batchSize: number): { sessions: number; quotas: number } {
    const expiredWindowBefore = Math.floor(now / AUTH_WINDOW_MS) * AUTH_WINDOW_MS
    const sessions = database.prepare("DELETE FROM sessions WHERE id IN (SELECT id FROM sessions WHERE expires_at <= ? LIMIT ?)").run(now, batchSize).changes
    const quotas = database.prepare("DELETE FROM auth_rate_limits WHERE (scope, subject, window_start) IN (SELECT scope, subject, window_start FROM auth_rate_limits WHERE window_start < ? LIMIT ?)").run(expiredWindowBefore, batchSize).changes
    return { sessions: Number(sessions), quotas: Number(quotas) }
  }

  function readAttempts(scope: string, subject: string, windowStart: number): number {
    const row = database.prepare("SELECT attempts FROM auth_rate_limits WHERE scope = ? AND subject = ? AND window_start = ?").get(scope, subject, windowStart)
    return row === undefined ? 0 : readNumber(row, "attempts")
  }

  function incrementAttempts(scope: string, subject: string, windowStart: number): void {
    database.prepare("INSERT INTO auth_rate_limits(scope, subject, window_start, attempts) VALUES (?, ?, ?, 1) ON CONFLICT(scope, subject, window_start) DO UPDATE SET attempts = attempts + 1")
      .run(scope, subject, windowStart)
  }

  return { consumeAuthQuota, createCustomer, findByEmail, findAgent, saveAgent, createSession, findSession, revokeSession, pruneExpired }
}

function decodeAccount(row: unknown): Account {
  return {
    id: readString(row, "id"),
    email: readString(row, "email"),
    passwordDigest: readString(row, "password_digest"),
    role: decodeRole(readString(row, "role")),
    createdAt: readNumber(row, "created_at"),
  }
}

function readString(row: unknown, key: string): string {
  const value = readField(row, key)
  if (typeof value !== "string") throw new Error(`stored ${key} is invalid`)
  return value
}

function readNumber(row: unknown, key: string): number {
  const value = readField(row, key)
  if (typeof value !== "number" || !Number.isSafeInteger(value)) throw new Error(`stored ${key} is invalid`)
  return value
}

function readField(row: unknown, key: string): unknown {
  if (typeof row !== "object" || row === null) throw new Error("stored row is invalid")
  return Reflect.get(row, key)
}

function decodeRole(role: string): AccountRole {
  if (role !== "customer" && role !== "agent") throw new Error("stored account role is invalid")
  return role
}

function withAccountStorage<Result>(operation: () => Result): Result {
  try {
    return operation()
  } catch (error) {
    if (isSQLiteBusyError(error)) throw new AccountError("storage_unavailable", "account storage is temporarily unavailable")
    throw error
  }
}
