# Implementation backlog

Implementation starts after approval of this backlog and `ARCHITECTURE.md`. Tasks run in order, one at a time on `main`. One coding agent owns the implementation and receives each next task and any fixes. The lead owns architecture, task briefs, and acceptance. Each task records its agent, fix rounds, commands and observed results, signed commit, and any stop.

Run the compiled program through HTTP and use a disposable SQLite database where prior state is needed. Use only the checks listed for the current task. Add no tests or test files. Each task ends with a signed commit after its checks. Stop on a signing failure and request approval before taking any further signing action. Run no Docker commands and do not push.

## 1. Repository, configuration, and service startup

**Owners.** Repository setup, `main.ts`, `infrastructure/config/`, `infrastructure/sqlite/`, `migrations/`, `pkg/logging/`, and the base `server/rest/` adapter.

**Build.** Initialize Git on `main`. Set up pinned TypeScript and Node declarations, lockfile, ignored local data and output, private ESM package, `npm run build`, and `npm start`. Build configuration parsing, connection setup, transactional migration discovery and version tracking, the request dispatcher, the Problem Details formatter, request logging, health routes, and bounded shutdown. Build the initial schema for accounts, sessions, auth quotas, tickets, and comments with constraints and indexes. Put versioned SQL beside the compiled output as a deployable asset.

**Show.** Compile with installed Node and start against a new database. Call both health routes, check unknown route and wrong method responses, and restart against the same database. Show safe startup failure with invalid config and a database marked newer than the service, and show shutdown releasing the listener and database. Record the local Git branch and signed commit result.

## 2. Customer accounts, sessions, and startup agent

**Owners.** `services/accounts/`, `repositories/accounts/`, `infrastructure/crypto/`, account and session handlers in `server/rest/`, and their wiring in `main.ts`.

**Build.** Add credential parsing and normalization, versioned scrypt digests, the bounded hash gate, persistent rate limits, signup, sign in, bearer lookup, and sign out. Provision the configured agent before listening. Support restart with the same credentials, password rotation with revocation, and safe startup failure on identity conflict. Add bounded pruning for sessions and rate limits as an Accounts operation for Maintenance to call.

**Show.** Use HTTP to sign up, repeat signup with mixed case and whitespace, and sign in. Compare the public replies for unknown email and wrong password. Inspect the disposable database for unique normalized accounts and digests. Exercise quota exhaustion, concurrent hash pressure, malformed bearer tokens, expired tokens, and sign out. Restart and show that the same agent and existing session survive. Rotate the agent password and show the old password and old sessions fail. Attempt startup against a database where a customer holds the configured agent email.

## 3. Ticket creation, visibility, and comments

**Owners.** `services/tickets/`, `repositories/tickets/`, ticket and comment handlers in `server/rest/`, and their wiring in `main.ts`.

**Build.** Add domain values, SQLite row decoding, and keyset reads. Build customer creation and scoped reads, agent reads, and safe comment insertion. Keep tickets and comments in separate collections. Enforce visibility inside storage queries and in the ticket service for writes. Apply text, identifier, and cursor validation. Define the full ticket state representation when introducing the ticket domain.

**Show.** Run as two customers and the configured agent. Create and read a ticket, exercise validation bounds, and show the other customer gets the same `404` for a hidden ticket as for an unknown ticket, including its comment routes. Show agent access, owner and agent comments, and pagination without duplicate records across pages. Show the agent cannot open a customer ticket. Restart and read stored tickets and comments.

## 4. Ticket lifecycle and maintenance

**Owners.** `services/tickets/`, `repositories/tickets/`, transition handlers in `server/rest/`, `server/maintenance/`, and their wiring in `main.ts`.

**Build.** Add the single transition function, transactional take, resolve and reopen, and deadline projection across ticket reads and mutations. Schedule bounded closure sweeps and housekeeping, and keep maintenance failures isolated and observable. Stop maintenance cleanly on shutdown.

**Show.** Take an open ticket, resolve it, reopen within the window, and resolve again to show the window resets. Send competing take requests and show exactly one succeeds. Exercise each forbidden actor or wrong state with its HTTP reason. Show comments on a resolved ticket before expiry, and seed prior resolutions in the disposable SQLite database to demonstrate the allowed side of the deadline and closed behavior at or after expiry. Verify closed reads, refusal of every available mutation, persisted closure at the calculated timestamp, and restart recovery. Report the exact boundary separately if wall clock timing does not let the live run observe equality.

## 5. HTTP and operating limits

**Owners.** `server/rest/`, `server/maintenance/`, `pkg/logging/`, `infrastructure/sqlite/`, and shutdown wiring in `main.ts`.

**Build.** Finish byte limits and deadlines for declared and streamed bodies, the proxy address contract, cache policy, bounded SQLite lock handling, correlated and redacted logs, and bounded connection draining. Keep all expected errors on the common formatter. Validate the chosen HTTP boundary behavior from the compiled process.

**Show.** Exercise oversize declared and streamed payloads, malformed JSON, unsupported media, slow or incomplete requests, invalid proxy headers, and missing auth. Check response status and body fields, relevant headers, and matching log IDs. Hold a lock on the disposable SQLite database, observe a bounded `503`, then release it and show normal service resumes. Send a real shutdown signal supported by the host and show listener and file release. Record any failure path the normal program cannot exercise.

## 6. Deployment runbook and acceptance

**Owners.** `README.md` for build output, environment variables, proxy rules, health checks, service operation, backup, restore, and upgrades. Existing coding owners handle any defects that a run exposes.

**Build.** Document the supported Node version, reproducible install and build, secret handling, startup failure messages that operators can act on, TLS proxy requirements, and local SQLite retention and recovery. Include example API calls for a full customer and agent workflow. Give exact offline backup and restore commands that handle WAL safely and revoke restored sessions before startup.

**Show.** Build from the locked dependencies and launch the packaged output with the documented settings. Walk through the customer and agent workflow using published commands. Create a backup, change live data, restore the backup to a disposable database, and show restored ticket history, revoked sessions, fresh sign in, and readiness. Verify the signed commits on `main`. Leave evidence for each requirement, and mark any proxy or deployment behavior unverified unless it was exercised.
