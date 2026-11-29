export type UserId = string;

export type Email = string & { readonly brand: "Email" };

export type Password = string & { readonly brand: "Password" };

export type Role = "customer" | "agent";

export type User = {
  id: UserId;
  email: Email;
  role: Role;
  createdAt: number;
};

export type NewUser = User & { passwordHash: string };

export type Credentials = {
  user: User;
  passwordHash: string;
};

export type RuleViolation = {
  code: string;
  detail: string;
};

export type InsertUserOutcome = "inserted" | "email_taken";

export type UserStore = {
  insertUser(record: NewUser): InsertUserOutcome;
  findCredentialsByEmail(email: Email): Credentials | undefined;
  updatePasswordHash(userId: UserId, passwordHash: string): void;
};

export type NewSession = {
  tokenHash: string;
  userId: UserId;
  createdAt: number;
  expiresAt: number;
};

export type StoredSession = {
  userId: UserId;
  role: Role;
  expiresAt: number;
};

export type SessionStore = {
  insertSession(record: NewSession): void;
  findSessionByTokenHash(tokenHash: string): StoredSession | undefined;
  deleteSessionsExpiredBy(nowMilliseconds: number): number;
};

export type Actor = {
  userId: UserId;
  role: Role;
};

export type AuthenticationResult = { ok: true; actor: Actor } | { ok: false; error: { kind: "token_invalid" } };

export type HashOutcome = { kind: "hashed"; hash: string } | { kind: "overloaded" };

export type VerifyOutcome = { kind: "match" } | { kind: "mismatch" } | { kind: "overloaded" };

export type PasswordHasher = {
  hash(password: string): Promise<HashOutcome>;
  verify(password: string, storedHash: string): Promise<VerifyOutcome>;
  verifyWithoutHash(password: string): Promise<VerifyOutcome>;
};

export type AccountsError =
  | { kind: "email_taken" }
  | { kind: "overloaded" }
  | { kind: "invalid_credentials" }
  | { kind: "too_many_attempts"; retryAfterSeconds: number };

export type SignUpInput = {
  email: Email;
  password: Password;
};

export type SignUpResult = { ok: true; user: User } | { ok: false; error: AccountsError };

export type SignInInput = {
  email: Email;
  password: string;
};

export type SignInResult = { ok: true; token: string; expiresAt: number } | { ok: false; error: AccountsError };

export type EnsureAgentInput = {
  email: string;
  password: string;
};

export type FieldViolation = {
  field: "email" | "password";
  violation: RuleViolation;
};

export type EnsureAgentError =
  | { kind: "invalid_fields"; violations: FieldViolation[] }
  | { kind: "email_belongs_to_customer" }
  | { kind: "overloaded" };

export type EnsureAgentResult = { ok: true } | { ok: false; error: EnsureAgentError };

export type AccountsService = {
  signUp(input: SignUpInput): Promise<SignUpResult>;
  signIn(input: SignInInput): Promise<SignInResult>;
  ensureAgent(input: EnsureAgentInput): Promise<EnsureAgentResult>;
  authenticate(token: string): AuthenticationResult;
  purgeExpiredSessions(): number;
};
