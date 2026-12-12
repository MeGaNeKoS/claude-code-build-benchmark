import type { Account, Actor, EmailAddress } from "./model.js"

export type AuthQuota = {
  ipAddress: string
  email: EmailAddress
  now: number
}

export type AccountRepository = {
  consumeAuthQuota(quota: AuthQuota): boolean
  createCustomer(account: Account, reservedEmail: EmailAddress): void
  findByEmail(email: EmailAddress): Account | null
  findAgent(): Account | null
  saveAgent(account: Account, passwordUnchanged: boolean): void
  createSession(sessionId: string, accountId: string, tokenDigest: string, expiresAt: number, createdAt: number): void
  findSession(tokenDigest: string, now: number): Actor | null
  revokeSession(tokenDigest: string): void
  pruneExpired(now: number, batchSize: number): { sessions: number; quotas: number }
}

export type PasswordCrypto = {
  hashPassword(password: string): Promise<string>
  verifyPassword(password: string, digest: string): Promise<boolean>
  createToken(): string
  digestToken(token: string): string
}

export type Clock = { now(): number }
export type IdGenerator = { next(): string }
