# Brief: E02/S01/T01 Sign up

## Must

1. `POST /auth/signup {"email":" Ana@Example.com ","password":"<12 characters>"}` answers `201` with `{id, email:"ana@example.com", role:"customer", createdAt}`: `id` a UUID, `createdAt` ISO 8601 UTC. No password or hash in the body.
2. The stored `password_hash` is the scrypt hash in the architecture document's parameters (N=2^15, r=8, p=1, 16 byte random salt, 64 byte key), stored as one self describing text value that holds the parameters, salt, and key, never the password.
3. The same email again, in any case or with surrounding spaces, answers `409 email_taken` with a `detail` saying that email already has an account. Two sign ups for one new email fired together: one `201`, one `409 email_taken`, one row; the unique constraint decides, never a read before the insert.
4. Bad input answers `400 request_invalid` with one entry per bad field in `errors`, each `{field, code, detail}`: email missing, not a string, not a valid address after trimming, or over 254 characters; password missing, not a string, under 12 or over 128 characters. Both fields bad gives two entries. A body that is not a JSON object answers `400 request_invalid` with one entry whose `field` is `body`. The `detail` of the problem says the request has invalid fields.
5. When 4 hashes are running and 100 more are waiting, a further sign up answers `503 overloaded` with `Retry-After: 1`, with no row written. Shown through a scratch entry that builds the program with `buildApp` and a slowed hasher.
6. The password appears in no log line at any level.
7. Existing behavior stays: every problem body still has the seven members; categories that carried a fixed `detail` keep it.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Read `ARCHITECTURE.md` again first (the Accounts defaults and the Storage schema). Write no tests.

This session runs headless and ends when no agent is working, so a background command dies with it. Run every command, build and lint included, in the foreground and wait for it, with a long timeout (up to 600000 ms). A server a run needs is started and stopped inside that one foreground command.

### Change map

- **Responsibility.** `src/services/accounts/`: the email and password rules (the limits live here and nowhere else), the `UserId`, `Email`, `Password`, `Role`, `User` types, the `UserStore` and `PasswordHasher` interfaces it needs, its product errors, and the `signUp` use case. `src/repositories/accounts/`: the users insert and row mapping, turning the unique violation on `email` into the product error. `src/infrastructure/password/`: scrypt hashing with the concurrency bound. `src/server/rest/`: the `/auth/signup` route, decoding the body, collecting field errors, mapping accounts product errors to categories; `problem.ts` gains per instance `detail` and field `errors`.
- **Dependency.** rest -> accounts; accounts store -> accounts, database; accounts -> clock; app -> accounts, accounts store, password. `password` imports no project module: `accounts` declares the `PasswordHasher` interface it needs, and `app` passes the implementation, which matches it by shape. No service imports rest, a store, or Fastify.
- **Boundary.** The JSON body is `unknown` until rest's `zod` schema gives it the shape `{email: string, password: string}`; then rest calls the accounts rule functions to turn each string into `Email` and `Password`, and only those reach `signUp`. A users row becomes `User` in the accounts store. `User` becomes the response JSON in rest (`createdAt` from milliseconds to ISO text there).
- **Seam.** `POST /auth/signup` on the running service.
- **Reuse.** `writeProblem`, `buildProblem`, the category table in `src/server/rest/problem.ts`; `buildRestServer` and `RestServer` in `src/server/rest/server.ts`; `buildApp`, `AppDependencies` in `src/app.ts`; `DatabaseConnection` in `src/infrastructure/database/database.ts`; `Clock` in `src/pkg/clock/clock.ts`. Libraries: `zod` for the body shape; `node:crypto` `scrypt`, `randomBytes`, `timingSafeEqual` (verify comes in T02, build it now only if the hasher's interface needs it), `randomUUID` for ids; `p-limit` for the concurrency bound and its pending count for the waiting bound; `better-sqlite3` for the insert and its constraint error code.

### Function plan

Route `POST /auth/signup` in a new `src/server/rest/accounts.routes.ts`, registered from `buildApp` (pass the accounts service into rest; `buildRestServer` or a route registration function takes it): decode the body with `zod` into `{email, password}` strings or field errors; call `parseEmail` and `parsePassword`, collecting every violation as a field error; any field error answers `request_invalid` with them; else `await accounts.signUp({ email, password })`; on success `201` with the user JSON; on failure map the product error.

- `parseEmail(raw: string): Email | RuleViolation` and `parsePassword(raw: string): Password | RuleViolation` in accounts. `RuleViolation` is `{ code: string, detail: string }`; rest adds the field name. Email is trimmed and lowercased before its checks.
- `signUp(input: { email: Email, password: Password }): Promise<SignUpResult>` on the accounts service, built with `{ users: UserStore, hasher: PasswordHasher, clock: Clock, newId: () => string }`. In order: `hasher.hash(password)`; overloaded becomes the `overloaded` product error; `users.insertUser({ id: newId(), email, passwordHash, role: "customer", createdAt: clock.nowMilliseconds() })`; `email_taken` from the store becomes that product error. `SignUpResult` is `{ ok: true, user: User } | { ok: false, error: AccountsError }`, with `AccountsError` a union of named kinds (`email_taken`, `overloaded`); later tasks add kinds.
- `insertUser(record: NewUser): "inserted" | "email_taken"` on the store from `createAccountsStore(db: DatabaseConnection)`; any other database error propagates (rest answers 500).
- `createPasswordHasher(): PasswordHasher` in password: `hash(password: string): Promise<{ kind: "hashed", hash: string } | { kind: "overloaded" }>`, at most 4 running and 100 waiting, past which it answers `overloaded` at once without queueing. The limits are named constants in this file.
- In `problem.ts`, `writeProblem` takes one structure, `{ code, requestId, detail?, errors? }`, and every existing caller passes it; `ProblemBody.errors` becomes `{ field, code, detail }[]`. New categories `email_taken` (409) and `overloaded` (503); the reply writer sets `Retry-After: 1` on `overloaded`. The product error to category mapping for accounts is one function in rest.

From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." and "Check a file's length with `wc -l` before adding to it." From the user: "Never run a docker command here." "Git: init on main, signed commits, no push."

When done: `npm run build` and `npm run lint` exit 0, scratch deleted, one signed Conventional Commit (`feat(accounts): ...`) staging files by name.

## Report

For each Must by number, the request or command you ran and what came back. Name the function that handles each What Breaks line for a server (costly requests, a probe for a hidden record: say what the approved design does) and for a store (two writers race), or why a line does not apply. Give the commit hash and `git log --show-signature -1` output.
