# Implementation backlog

[Architecture](ARCHITECTURE.md) defines the product rules, API and module boundaries. Execute the tasks in order after approval. The lead accepts each task. One coding agent owns the implementation and receives the next task or any correction through the same agent session.

## 1. Initialize the project on main

Create the Git repository on `main` and set up a single Cargo binary package using the installed Rust 1.94 toolchain and edition 2024. Add the approved dependencies with Rust 1.94 compatibility, commit `Cargo.lock`, and exclude build output, local data and credentials. Keep dependency features limited to the service's needs. The first signed commit includes the approved architecture and backlog.

Acceptance. Show the active branch and build the package with the locked dependencies. Verify the linked SQLite release has the WAL reset fix. Verify the first commit carries a signature. Stop on signing failure and report the failing command.

## 2. Wire startup, SQLite and the HTTP boundary

Implement the composition root, configuration and platform shutdown. Apply the initial migration for all four tables and open the configured pool. Wire liveness, readiness, request IDs, bounded bodies and deadlines, panic handling and the shared error formatter. Keep the listener startup gate ready for agent reconciliation in task 3.

Acceptance. Run the service against a fresh disposable database. Observe the two health responses, restart against the same file, and observe startup refusal with missing config or a database path that cannot open. Send an unknown route and a wrong method, and inspect the status, media type, request ID and `Allow` header where applicable. Observe a graceful stop. Confirm readiness with a working database and show a real database probe failure if reproducible without changing the binary.

## 3. Deliver signup, sessions and agent bootstrap

Implement account and session types and use cases, the account repository, the credentials adapter and the account and session routes. Compose agent bootstrap ahead of the listener. Apply the signup and sign in throttles, session cap and password rotation rules.

Acceptance. From the running API, sign up with mixed case, repeat signup with a different password and show the original password still works. Observe uniform invalid credential responses, malformed input rejection, bearer challenges, an expired session denial, session eviction, sign out and denial of the revoked token. Show a successful agent sign in, the same agent ID and still valid session after restart, password rotation with old sessions revoked, and startup failure for a changed agent email or customer collision. Show a `429` on the credential limit and the documented retry header. Use disposable data and never print a bearer token or password in the report.

## 4. Deliver ticket access, comments and transitions

Implement ticket values and domain decisions, the repository and transactional writes, and all ticket and comment routes. Connect the existing account actor to every protected route. Apply pagination, idempotency and the precise closure deadline.

Acceptance. Run with two customer accounts and the configured agent. Create, list, read and comment as the owner. Show that the other customer cannot see or comment on the ticket, the agent can see and comment across accounts, and the lists page without overlap. Repeat creation and commenting with the same key and payload, and then send changed payloads with those keys. Exercise take, resolution, reopen and a second resolution, including rejected actions from the wrong role or state. Send two concurrent requests to take one open ticket and observe one success and one conflict. Use the real disposable SQLite file to arrange a resolution shortly before the deadline and one already at or past it. Show that the first can reopen and that the second reads as closed after restart and refuses all ticket and comment writes. Confirm the closed record and its comments stay unchanged. Show late resolution or reopen behavior through the normal HTTP routes.

## 5. Document operation and accept the integrated service

Add a README with native build and run commands, configuration, the API contract and example requests, proxy requirements, and SQLite backup and restore commands. Keep credentials, scratch databases and generated files out of Git. Record any reproducible failure and return fixes to the same coding agent.

Acceptance. Run formatting, lint and a locked native build against the installed toolchain. Run the documented start, sign in, ticket lifecycle and shutdown against the built binary with the real database. Exercise the backup and restore using the documented commands on disposable data. Verify migrations and credentials survive restart and confirm the repository is clean on `main` with signed commits.

## Execution record

Use one task at a time and reuse the coding agent for fixes. Each task lands in signed commits on `main`. Use focused Cargo checks and direct runs of the built service. For time dependent cases, prepare the necessary rows in the real disposable database. Keep acceptance commands inline and record the observed responses. Record blocked or unobserved criteria with the reason. Commands that can exceed one minute run in the background. Write no tests or test files. Never run Docker, push, change Codex settings or access excluded projects or benchmark records.
