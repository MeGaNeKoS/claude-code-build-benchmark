import type { Clock } from "../../pkg/clock/clock.js";
import type { SignInAttempts } from "./accounts.attempts.js";
import { hashSessionToken, SESSION_LIFETIME_MILLISECONDS } from "./accounts.session.js";
import type {
  AccountsService,
  Credentials,
  PasswordHasher,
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
  };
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
