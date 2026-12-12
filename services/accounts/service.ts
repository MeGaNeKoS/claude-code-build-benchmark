import { AccountError } from "./errors.js"
import { parseEmail, parsePassword } from "./credentials.js"
import type { Account, Actor, EmailAddress, Session } from "./model.js"
import type { AccountRepository, Clock, IdGenerator, PasswordCrypto } from "./ports.js"

const HASH_CONCURRENCY = 2
const SESSION_DURATION_MS = 43200000
const AUTH_WINDOW_MS = 900000
const PRUNE_BATCH_SIZE = 500

export type AccountService = ReturnType<typeof createAccountService>

export function createAccountService(dependencies: {
  repository: AccountRepository
  crypto: PasswordCrypto
  clock: Clock
  ids: IdGenerator
  agentEmail: EmailAddress
  dummyDigest: string
}): {
  signup(emailValue: unknown, passwordValue: unknown, ipAddress: string): Promise<void>
  signIn(emailValue: unknown, passwordValue: unknown, ipAddress: string): Promise<Session>
  authenticate(tokenValue: string | undefined): Actor
  authenticateAsync(tokenValue: string | undefined): Promise<Actor>
  signOut(tokenValue: string | undefined): void
  provisionAgent(passwordValue: unknown): Promise<void>
  pruneExpired(): { sessions: number; quotas: number }
} {
  let activeHashes = 0
  const { repository, crypto, clock, ids, agentEmail, dummyDigest } = dependencies

  async function runHash<T>(operation: () => Promise<T>): Promise<T> {
    if (activeHashes >= HASH_CONCURRENCY) throw new AccountError("rate_limited", "too many credential operations")
    activeHashes += 1
    try {
      return await operation()
    } finally {
      activeHashes -= 1
    }
  }

  async function signup(emailValue: unknown, passwordValue: unknown, ipAddress: string): Promise<void> {
    const email = parseEmail(emailValue)
    const password = parsePassword(passwordValue)
    consumeQuota(email, ipAddress)
    const passwordDigest = await runHash(() => crypto.hashPassword(password))
    const account: Account = { id: ids.next(), email, passwordDigest, role: "customer", createdAt: clock.now() }
    repository.createCustomer(account, agentEmail)
  }

  async function signIn(emailValue: unknown, passwordValue: unknown, ipAddress: string): Promise<Session> {
    const email = parseEmail(emailValue)
    const password = parsePassword(passwordValue)
    consumeQuota(email, ipAddress)
    const account = repository.findByEmail(email)
    const validPassword = await runHash(() => crypto.verifyPassword(password, account?.passwordDigest ?? dummyDigest))
    if (!account || !validPassword) throw new AccountError("invalid_credentials", "email or password is incorrect")
    const accessToken = crypto.createToken()
    const expiresAt = clock.now() + SESSION_DURATION_MS
    repository.createSession(ids.next(), account.id, crypto.digestToken(accessToken), expiresAt, clock.now())
    return { accessToken, expiresAt }
  }

  function authenticate(tokenValue: string | undefined): Actor {
    if (!tokenValue) throw new AccountError("authorization_required", "bearer credentials are required")
    const actor = repository.findSession(crypto.digestToken(tokenValue), clock.now())
    if (!actor) throw new AccountError("authorization_required", "bearer credentials are invalid")
    return actor
  }

  async function authenticateAsync(tokenValue: string | undefined): Promise<Actor> {
    return authenticate(tokenValue)
  }

  function signOut(tokenValue: string | undefined): void {
    if (!tokenValue) throw new AccountError("authorization_required", "bearer credentials are required")
    authenticate(tokenValue)
    repository.revokeSession(crypto.digestToken(tokenValue))
  }

  async function provisionAgent(passwordValue: unknown): Promise<void> {
    const password = parsePassword(passwordValue)
    const existingAgent = repository.findAgent()
    if (existingAgent && existingAgent.email !== agentEmail) throw new AccountError("agent_identity_conflict", "configured agent does not match stored agent")
    const existingEmail = repository.findByEmail(agentEmail)
    if (existingEmail && existingEmail.role !== "agent") throw new AccountError("agent_identity_conflict", "configured agent email belongs to a customer")
    const passwordUnchanged = existingAgent ? await crypto.verifyPassword(password, existingAgent.passwordDigest) : false
    if (passwordUnchanged) return
    const passwordDigest = await runHash(() => crypto.hashPassword(password))
    const account: Account = existingAgent
      ? { ...existingAgent, passwordDigest }
      : { id: ids.next(), email: agentEmail, passwordDigest, role: "agent", createdAt: clock.now() }
    repository.saveAgent(account, false)
  }

  function pruneExpired(): { sessions: number; quotas: number } {
    return repository.pruneExpired(clock.now(), PRUNE_BATCH_SIZE)
  }

  function consumeQuota(email: EmailAddress, ipAddress: string): void {
    if (!repository.consumeAuthQuota({ ipAddress, email, now: clock.now() })) throw new AccountError("rate_limited", "authentication attempt limit reached")
  }

  return { signup, signIn, authenticate, authenticateAsync, signOut, provisionAgent, pruneExpired }
}
