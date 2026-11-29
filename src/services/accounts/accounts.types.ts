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

export type RuleViolation = {
  code: string;
  detail: string;
};

export type InsertUserOutcome = "inserted" | "email_taken";

export type UserStore = {
  insertUser(record: NewUser): InsertUserOutcome;
};

export type HashOutcome = { kind: "hashed"; hash: string } | { kind: "overloaded" };

export type PasswordHasher = {
  hash(password: string): Promise<HashOutcome>;
};

export type AccountsError = { kind: "email_taken" } | { kind: "overloaded" };

export type SignUpInput = {
  email: Email;
  password: Password;
};

export type SignUpResult = { ok: true; user: User } | { ok: false; error: AccountsError };

export type AccountsService = {
  signUp(input: SignUpInput): Promise<SignUpResult>;
};
