import type { Clock } from "../../pkg/clock/clock.js";
import type {
  AccountsService,
  PasswordHasher,
  SignUpInput,
  SignUpResult,
  User,
  UserId,
  UserStore,
} from "./accounts.types.js";

export type AccountsDependencies = {
  users: UserStore;
  hasher: PasswordHasher;
  clock: Clock;
  newId: () => UserId;
};

export function createAccountsService(deps: AccountsDependencies): AccountsService {
  return {
    signUp: (input) => signUp(deps, input),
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
