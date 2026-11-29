import type { Clock } from "../../pkg/clock/clock.js";
import type { SignInAttempts } from "./accounts.attempts.js";
import { parseEmail, parsePassword } from "./accounts.rules.js";
import { hashSessionToken, SESSION_LIFETIME_MILLISECONDS } from "./accounts.session.js";
import type {
  AccountsService,
  AuthenticationResult,
  Credentials,
  Email,
  EnsureAgentInput,
  EnsureAgentResult,
  FieldViolation,
  PasswordHasher,
  Password,
  SessionStore,
  SignInInput,
  SignInResult,
  SignUpInput,
  SignUpResult,
  User,
  UserId,
  UserStore,
  VerifyOutcome,
} from "./accounts.types.js";

export type AccountsDependencies = {
  users: UserStore;
  sessions: SessionStore;
  hasher: PasswordHasher;
  attempts: SignInAttempts;
  clock: Clock;
  newId: () => UserId;
  newToken: () => string;
};

export function createAccountsService(deps: AccountsDependencies): AccountsService {
  return {
    signUp: (input) => signUp(deps, input),
    signIn: (input) => signIn(deps, input),
    ensureAgent: (input) => ensureAgent(deps, input),
    authenticate: (token) => authenticate(deps, token),
    purgeExpiredSessions: () => deps.sessions.deleteSessionsExpiredBy(deps.clock.nowMilliseconds()),
  };
}

function authenticate(deps: AccountsDependencies, token: string): AuthenticationResult {
  const session = deps.sessions.findSessionByTokenHash(hashSessionToken(token));
  if (session === undefined || session.expiresAt <= deps.clock.nowMilliseconds()) {
    return { ok: false, error: { kind: "token_invalid" } };
  }
  return { ok: true, actor: { userId: session.userId, role: session.role } };
}

async function signUp(deps: AccountsDependencies, input: SignUpInput): Promise<SignUpResult> {
  const hashed = await deps.hasher.hash(input.password);
  if (hashed.kind === "overloaded") {
    return { ok: false, error: { kind: "overloaded" } };
  }
  const user: User = {
    id: deps.newId(),
    email: input.email,
    role: "customer",
    createdAt: deps.clock.nowMilliseconds(),
  };
  const outcome = deps.users.insertUser({ ...user, passwordHash: hashed.hash });
  if (outcome === "email_taken") {
    return { ok: false, error: { kind: "email_taken" } };
  }
  return { ok: true, user };
}

async function signIn(deps: AccountsDependencies, input: SignInInput): Promise<SignInResult> {
  const lock = deps.attempts.lockFor(input.email);
  if (lock.kind === "locked") {
    return { ok: false, error: { kind: "too_many_attempts", retryAfterSeconds: lock.retryAfterSeconds } };
  }
  const credentials = deps.users.findCredentialsByEmail(input.email);
  const outcome = await checkPassword(deps.hasher, input.password, credentials);
  if (outcome.kind === "overloaded") {
    return { ok: false, error: { kind: "overloaded" } };
  }
  if (credentials === undefined || outcome.kind === "mismatch") {
    deps.attempts.recordFailure(input.email);
    return { ok: false, error: { kind: "invalid_credentials" } };
  }
  return startSession(deps, credentials);
}

function checkPassword(
  hasher: PasswordHasher,
  password: string,
  credentials: Credentials | undefined,
): Promise<VerifyOutcome> {
  if (credentials === undefined) {
    return hasher.verifyWithoutHash(password);
  }
  return hasher.verify(password, credentials.passwordHash);
}

function startSession(deps: AccountsDependencies, credentials: Credentials): SignInResult {
  const token = deps.newToken();
  const createdAt = deps.clock.nowMilliseconds();
  const expiresAt = createdAt + SESSION_LIFETIME_MILLISECONDS;
  deps.sessions.insertSession({
    tokenHash: hashSessionToken(token),
    userId: credentials.user.id,
    createdAt,
    expiresAt,
  });
  return { ok: true, token, expiresAt };
}

type ParsedAgentCredentials =
  | { ok: true; email: Email; password: Password }
  | { ok: false; violations: FieldViolation[] };

async function ensureAgent(deps: AccountsDependencies, input: EnsureAgentInput): Promise<EnsureAgentResult> {
  const parsed = parseAgentCredentials(input);
  if (!parsed.ok) {
    return { ok: false, error: { kind: "invalid_fields", violations: parsed.violations } };
  }
  const existing = deps.users.findCredentialsByEmail(parsed.email);
  if (existing?.user.role === "customer") {
    return { ok: false, error: { kind: "email_belongs_to_customer" } };
  }
  const hashed = await deps.hasher.hash(parsed.password);
  if (hashed.kind === "overloaded") {
    return { ok: false, error: { kind: "overloaded" } };
  }
  writeAgent(deps, existing, parsed.email, hashed.hash);
  return { ok: true };
}

function parseAgentCredentials(input: EnsureAgentInput): ParsedAgentCredentials {
  const email = parseEmail(input.email);
  const password = parsePassword(input.password);
  if (typeof email === "string" && typeof password === "string") {
    return { ok: true, email, password };
  }
  const violations: FieldViolation[] = [];
  if (typeof email !== "string") {
    violations.push({ field: "email", violation: email });
  }
  if (typeof password !== "string") {
    violations.push({ field: "password", violation: password });
  }
  return { ok: false, violations };
}

function writeAgent(
  deps: AccountsDependencies,
  existing: Credentials | undefined,
  email: Email,
  passwordHash: string,
): void {
  if (existing !== undefined) {
    deps.users.updatePasswordHash(existing.user.id, passwordHash);
    return;
  }
  const outcome = deps.users.insertUser({
    id: deps.newId(),
    email,
    role: "agent",
    createdAt: deps.clock.nowMilliseconds(),
    passwordHash,
  });
  if (outcome === "email_taken") {
    throw new Error("the agent email was registered while the agent account was being created");
  }
}
