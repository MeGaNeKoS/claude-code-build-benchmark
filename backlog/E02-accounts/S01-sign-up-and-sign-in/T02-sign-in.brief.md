# Brief: E02/S01/T02 Sign in

## Must

1. `POST /auth/signin {"email":" Ana@Example.com ","password":"<her password>"}` for a registered customer answers `200 {token, expiresAt}`: `token` is 32 random bytes in base64url, `expiresAt` ISO 8601 UTC exactly 24 hours after the sign in. The `sessions` table holds a row with the token's SHA-256 hash (never the token), the user's id, `created_at`, and `expires_at`.
2. A wrong password and an unknown email both answer `401 invalid_credentials` with `WWW-Authenticate: Bearer` and the same body apart from `request_id`, `detail` saying the email or password is wrong. Both paths run one full scrypt derivation, so their times differ by less than one hash: show it by timing 10 of each in a run and giving the means.
3. Failed sign ins are counted per normalized email, whether or not the email is registered. Once an email has 5 failures inside a 15 minute window that starts at its first counted failure, every sign in for it answers `429 too_many_attempts` with `Retry-After` set to the whole seconds left in the window (at least 1), even with the right password, and runs no hash. Another email is unaffected. When the window ends, sign in works again and counting starts over. A successful sign in does not reset the count. Window end is shown through a scratch entry with a stand-in clock.
4. At most 10,000 emails are tracked. When a new email would exceed that, expired windows are dropped first, then the oldest window.
5. Bad body: email missing, not a string, or failing `parseEmail`; password missing, not a string, empty, or over 128 characters: `400 request_invalid` with one `{field, code, detail}` entry per bad field, as sign up does. A body that is not a JSON object gives the one `body` entry. A 400 counts no failure.
6. The hashing bound covers sign in too: verification goes through the same limiter as hashing (4 running, 100 waiting); past it, `503 overloaded` with `Retry-After: 1`, and no failure is counted.
7. The password and the token appear in no log line at any level.
8. Sign up behaves as before.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Write no tests.

This session runs headless and ends when no agent is working, so a background command dies with it. Run every command, build and lint included, in the foreground and wait for it, with a long timeout (up to 600000 ms). A server a run needs is started and stopped inside that one foreground command.

### Change map

- **Responsibility.** `src/services/accounts/`: the `signIn` use case; the sign in attempt limit (its 5, 15 minutes, and 10,000 are named constants there and nowhere else) in a file of its own, holding in memory state behind functions that take the clock; the token and session rules (24 hour life, SHA-256 of the token). `src/repositories/accounts/`: finding a user with its password hash by email, inserting a session. `src/infrastructure/password/`: verifying a password against a stored hash, and running an equal cost derivation when there is no stored hash, both under the existing limiter. `src/server/rest/accounts.routes.ts`: `POST /auth/signin`, decoding, mapping the new product errors. `src/server/rest/problem.ts`: categories `invalid_credentials` (401) and `too_many_attempts` (429), and a `retryAfterSeconds` member on the `writeProblem` structure, which `overloaded` and `shutting_down` then pass as 1.
- **Dependency.** Unchanged edges: rest -> accounts; accounts store -> accounts, database; accounts -> clock; app -> accounts, accounts store, password, clock. `password` still imports no project module.
- **Boundary.** The body is `unknown` until the `zod` shape and `parseEmail` give `Email`; the password string goes on as given. The token leaves the service once, in the `signIn` result; only its hash reaches the store. Milliseconds become ISO text in rest.
- **Seam.** `POST /auth/signin` on the running service.
- **Reuse.** `parseEmail` in `src/services/accounts/accounts.rules.ts`; `createAccountsService`, `AccountsDependencies` in `accounts.service.ts`; `UserStore`, `PasswordHasher`, `AccountsError`, `AccountsService` in `accounts.types.ts`; `createAccountsStore` and `isEmailUniqueViolation` in `src/repositories/accounts/accounts.store.ts`; `createPasswordHasher`, `formatHash`, `deriveScryptKey`, the limiter in `src/infrastructure/password/password.hasher.ts`; `registerAccountRoutes`, `decodeField`, `notStringError`, `categoryForAccountsError` in `src/server/rest/accounts.routes.ts`; `writeProblem` in `problem.ts`; `buildApp` in `src/app.ts`. Libraries: `node:crypto` `randomBytes` (token), `createHash` (SHA-256), `timingSafeEqual` (key compare), `scrypt`; `zod`; `better-sqlite3`.

### Function plan

Route `POST /auth/signin`: decode the body to `{ email: Email, password: string }` or field errors (400); `await accounts.signIn(input)`; success `200 { token, expiresAt }`; failure through `categoryForAccountsError`, with `too_many_attempts` passing its `retryAfterSeconds`.

`signIn(input: SignInInput): Promise<SignInResult>` on the accounts service, in order:
1. `attempts.lockFor(email)`: locked gives the `too_many_attempts` error with its seconds left; no hash runs.
2. `users.findCredentialsByEmail(email): { user: User, passwordHash: string } | undefined`.
3. Found: `hasher.verify(password, passwordHash)`; not found: `hasher.verifyWithoutHash(password)`, which always gives `mismatch`. Each returns `{ kind: "match" } | { kind: "mismatch" } | { kind: "overloaded" }`.
4. `overloaded` gives that error. `mismatch` calls `attempts.recordFailure(email)` and gives `invalid_credentials`.
5. `match`: `token = newToken()`; `sessions.insertSession({ tokenHash: hashToken(token), userId, createdAt: now, expiresAt: now + SESSION_LIFETIME })`; success `{ token, expiresAt }`.

`AccountsDependencies` gains `sessions: SessionStore`, `newToken: () => string` (built in `app` from `randomBytes`), and the attempts state, built in `app` with the clock. `AccountsError` gains `invalid_credentials` and `too_many_attempts` (with `retryAfterSeconds`). `verify` reads the parameters and salt from the stored text, so a hash stays verifiable if the constants change; a stored hash it cannot parse is an error that propagates (500), never a mismatch.

From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." and "Check a file's length with `wc -l` before adding to it." From the user: "Never run a docker command here." "Git: init on main, signed commits, no push."

When done: `npm run build` and `npm run lint` exit 0 in the foreground, scratch deleted, one signed Conventional Commit (`feat(accounts): ...`) staging files by name.

## Report

For each Must by number, the request or command you ran and what came back. Name the function that handles each What Breaks line for a server (costly requests; a probe for a hidden record; repeated action on one target) and for a duty owed on every exit, or why a line does not apply. Give the commit hash and `git log --show-signature -1` output.
