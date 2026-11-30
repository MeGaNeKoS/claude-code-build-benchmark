# Brief: E02/S01/T03 Agent account from config

## Must

1. On a fresh database, start with `AGENT_EMAIL=" Agent@Example.com "` and a valid `AGENT_PASSWORD`; then `POST /auth/signin` with `agent@example.com` and that password answers `200` with a token, and `users` holds that email once with role `agent`. The agent account exists before the server listens.
2. Restart with the same config: still one agent row, same `id`, sign in works.
3. Restart with a different `AGENT_PASSWORD`: the new one signs in (`200`), the old one answers `401 invalid_credentials`.
4. `AGENT_EMAIL` already registered as a customer (sign up first, then restart with that email): start exits 1, the fatal log line says that `AGENT_EMAIL` belongs to a customer account, the row is unchanged, and the server never listens.
5. `AGENT_PASSWORD` under 12 or over 128 characters, or an `AGENT_EMAIL` that fails `parseEmail`: start exits 1 with a message naming the variable and the rule it breaks (the same rule text sign up uses), and no row is written.
6. The agent password appears in no log line.
7. Sign up and sign in behave as before.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Write no tests.

This session runs headless and ends when no agent is working, so a background command dies with it. Run every command, build and lint included, in the foreground and wait for it, with a long timeout (up to 600000 ms). A server a run needs is started and stopped inside that one foreground command.

### Change map

- **Responsibility.** `src/services/accounts/`: the `ensureAgent` use case (create the agent, or reset its password, or refuse a customer's email), using `parseEmail` and `parsePassword`. `src/repositories/accounts/`: updating a user's password hash. `src/app.ts`: exposing the bootstrap step to main and turning its refusal into a startup error whose message names the config variable. `src/main.ts`: calling it after migrations and before listen; a failure takes the existing `start failed` path (exit 1).
- **Dependency.** No new edge. main still imports only app, config, database (and clock and the rest types it already imports); it reaches accounts only through what `buildApp` returns.
- **Boundary.** The config strings become `Email` and `Password` through the accounts rules inside `ensureAgent`; nothing else parses them.
- **Seam.** Starting `dist/main.js` with the environment, then `POST /auth/signin`.
- **Reuse.** `parseEmail`, `parsePassword` in `src/services/accounts/accounts.rules.ts`; `createAccountsService`, `AccountsDependencies` in `accounts.service.ts`; `UserStore` (`insertUser`, `findCredentialsByEmail`), `PasswordHasher.hash`, `Credentials` in `accounts.types.ts`; `createAccountsStore` in `src/repositories/accounts/accounts.store.ts`; `buildApp`, `AppDependencies` in `src/app.ts`; `main`, `readConfig` in `src/main.ts`.

### Function plan

`main()` gains one step: after `buildApp`, `await app.bootstrapAgent()`, before `listen`. `buildApp` returns `{ rest, bootstrapAgent }` (rename what `main` uses to match).

- `bootstrapAgent(): Promise<void>` built in `src/app.ts` from `config.agentEmail` and `config.agentPassword`: calls `accounts.ensureAgent({ email, password })`; a refusal throws an `Error` whose message names `AGENT_EMAIL` or `AGENT_PASSWORD` and the reason; `main`'s existing catch logs it and exits 1.
- `ensureAgent(input: { email: string, password: string }): Promise<EnsureAgentResult>` on the accounts service, in order: `parseEmail`, `parsePassword` (each violation returned as `{ field: "email" | "password", violation }`, both checked before any write); `users.findCredentialsByEmail(email)`; a customer gives `email_belongs_to_customer`; `hasher.hash(password)` (`overloaded` is returned as an error); an agent found gets `users.updatePasswordHash(id, hash)`; none found gets `users.insertUser({ ..., role: "agent" })`. `EnsureAgentResult` is `{ ok: true } | { ok: false, error: EnsureAgentError }` with named kinds.
- `updatePasswordHash(userId: UserId, passwordHash: string): void` on the accounts store; a row count other than 1 throws.

From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." and "Check a file's length with `wc -l` before adding to it." From the user: "One agent account is created at startup from config." "Never run a docker command here." "Git: init on main, signed commits, no push."

When done: `npm run build` and `npm run lint` exit 0 in the foreground, scratch deleted, one signed Conventional Commit (`feat(accounts): ...`) staging files by name.

## Report

For each Must by number, the command or request you ran and what came back. Name the function that handles each What Breaks line for a command (required input missing or invalid) or why a line does not apply. Give the commit hash and `git log --show-signature -1` output.
