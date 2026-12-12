# Ticket Desk backlog

The architecture and backlog require approval before setup or code. Work proceeds in order on `main`. The lead owns architecture, briefs, and acceptance. One coding agent owns setup, service files, migrations, and the operator and API documentation. The lead assigns the work one item at a time, reuses that agent for fixes and follow-up work, and accepts each item from a run of the built program or the repository command it changes.

Launch the implementation owner with `fork_turns: "none"`, `model: "gpt-6-luna"`, and `reasoning_effort: "low"`. A specific complex task can move to Sol 6.2 medium after a demonstrated Luna failure. Record the failure and reason before escalation. Wait on running agents with `wait_agent` and `timeout_ms: 600000`. Use signed commits only and stop on signing failure. Work stays inside this folder. Delivery uses the installed Python and excludes Docker, pushes, Codex settings changes, zenlog, dl360, sibling projects, benchmark records, and test files.

## TD1. Repository and service entry

**Deliver.** Initialize Git on `main`. Add ignore rules for local virtual environments, caches, database files and journals, local secrets, and build output. Create a virtual environment with the installed Python 3.11.9. Resolve compatible versions of the architecture's approved dependencies and pin the resolved versions. Wire `python -m ticket_desk`, environment settings validation, ASGI startup and shutdown, and structured request logs. Keep the private listener defaults and install a minimal readiness contract for TD2 to back with SQLite. Record the runtime and install command in the README.

**Function plan.** Load configuration, build the app and its dependencies, then serve it. Have the configuration loader parse typed values and report a missing or invalid setting by name. Give the ASGI lifecycle a single startup and shutdown path.

**Accept.** Observe the configured branch and interpreter/dependency versions. Run the module with a missing setting and a malformed port and observe a nonzero exit with the setting named. Run with local disposable settings, get a liveness response and request ID, and observe a clean stop. Create and verify the first signed commit, including the approved design documents.

## TD2. SQLite and startup agent

**Deliver.** Implement the approved schema, numbered migration runner, connection and transaction handling, readiness probe, identity store, and startup agent provisioning. Run migrations before provisioning and both before serving. Catch unique constraint races through the store. Use atomic password rotation plus session revocation.

**Function plan.** Open the database, apply pending migrations in order, provision the configured agent, and declare readiness. For provisioning, find the singleton account, decide create, preserve, rotate, or refuse, and commit the allowed outcome in one write transaction. Readiness uses the configured database and checks schema availability.

**Accept.** Start with a fresh local database and observe the expected schema version and exactly one agent. Restart and observe unchanged account ID and hash. Restart with a changed agent password and observe the same account ID, a new hash, and retained schema/data. Demonstrate the changed-email refusal without a second account. Exercise readiness during a temporary SQLite lock or inaccessible database and after recovery. Customer collision and session revocation are exercised through the identity flow after TD3.

## TD3. Identity API

**Deliver.** Add signup, sign in, and bearer authentication. Apply canonical email and password validation, generic signup and login behavior, dummy hash verification, token issuance and lookup, and uniform problem responses. Bound credential work and apply IP and email admission. Keep logs free of credentials and user text.

**Function plan.** Signup validates credentials, admits the attempt, hashes once, and inserts the customer if absent. Sign in validates and admits the attempt, loads the hash or dummy hash, verifies once, and persists a session digest on success. Authentication parses the bearer header, looks up the session and account, checks expiry, and returns a typed actor. Map typed outcomes through the shared problem formatter.

**Accept.** Run signup twice with case variants and observe the same response plus one customer row. Run valid and invalid sign ins for customers and the agent. Compare wrong password and unknown account response status and stable detail. Use a real authenticated route once TD4 lands to show missing, malformed, expired, and valid bearer behavior. Inspect disposable database rows for hashed credentials and token digests. Demonstrate a normalized email rate limit across distinct trusted client IPs, a per-IP limit across distinct emails, and bounded credential admission under concurrent requests. Use a disposable customer email as the configured agent on a restarted process and observe a startup refusal. Rotate a previously signed-in agent's password and observe that the old session is rejected, the old password fails, and the new password signs in.

## TD4. Ticket visibility and comments

**Deliver.** Add ticket creation, list and detail reads, comment creation and listing, keyset pagination, and creation replay behavior. Keep role and ownership checks in Tickets. Scope ticket SQL by owner for customer reads and enforce authorization before returning any item or comment.

**Function plan.** Creation authorizes the actor, establishes validated values, looks up the request key in a write transaction, and returns the replay or inserts the record. Reads resolve the actor's scope, load a bounded page or one visible ticket, apply its current view, and encode the result. Commenting loads the visible ticket under the write lock, checks replay and eligibility, and inserts one comment. TD5 supplies the full state and cutoff decisions.

**Accept.** Use two customers and an agent. Create tickets, observe assigned IDs and `open`, check each customer's list and detail scope, and confirm the agent sees both. Attempt to read and comment on another customer's ticket and compare with a missing ticket response. Show owner and agent comments. Demonstrate ticket and comment replays, conflicting reuse of a key, and two simultaneous creates using the same key. Traverse a limited ticket page and comment page, including stable order and a malformed or out-of-scope cursor. Exercise input errors for every create shape and the agent's ticket creation refusal.

## TD5. Ticket lifecycle and maintenance

**Deliver.** Implement the shared transition function, action routes, exact deadline projection, durable closure, and expired-session cleanup. Sample time under the write lock before deciding. Start a bounded maintenance loop that closes overdue rows and deletes expired sessions without changing comments. Log and handle malformed rows and transient storage failures within the architecture's retry bounds.

**Function plan.** For a transition, start the transaction, load the visible current ticket, sample UTC, and pass actor and action into the domain decision. Persist a successful outcome or return the typed refusal. For maintenance, select due IDs, reload each under its write lock, apply the same closure decision, and commit; then delete a bounded set of expired sessions.

**Accept.** Exercise `open → in_progress → resolved → open`, verify assignment and timestamps after each action, confirm comments survive, and resolve the ticket again so it gets a fresh deadline. Drive two concurrent take requests and observe one success with one clear refusal. Try unauthorized and invalid actions, including customer take, resolve before take, take twice, agent reopen, and reopen on an open ticket. Seed resolution times in the real SQLite database to show just inside and outside the window via HTTP. If the exact equality case cannot be observed through a real-time HTTP request, record it as unverified by the run. Observe an overdue ticket returned as closed before persistence, then persisted after maintenance or restart. Attempt every ticket mutation against a closed ticket and confirm the visible record and comment list remain identical. Confirm expired bearer sessions are refused before cleanup and removed afterward. Exercise storage contention and confirm the next healthy request succeeds.

## TD6. Operational delivery and final acceptance

**Deliver.** Finish the API reference, including accurate OpenAPI error responses, and the operator runbook. Cover proxy forwarding and limits, service supervisor, persistent database location, deployment secrets and agent rotation, log fields, and backup and restore. Complete application body size and deadline enforcement, overload behavior, structured refusal logs, and graceful drain. Keep Swagger UI or generated schema endpoints private to local operators if the implementation serves them.

**Function plan.** Establish request ID and admission, read bounded input, dispatch, and record one response outcome. Reject over-budget requests at the layer that can enforce their budget. On shutdown, stop accepting work, stop maintenance, drain requests up to the configured bound, and release runtime resources.

**Accept.** From the documented launch command, run the full customer and agent path against the live service. Send malformed JSON, wrong media type, an oversized declared and chunked body, an incomplete body, an unknown route, and a wrong method. Observe status, problem shape and headers, and continued service. Exercise health endpoints, graceful shutdown, and backup and restore on disposable local data. Verify the restored copy preserves tickets and comments. Report proxy behavior from a real configured proxy only if one is available for the run. Report any production path actually left unverified, with the reason. Use focused live invocations and ephemeral data instead of writing a test suite or test files. End with verified signed commits on `main` and a clean tree.

## Execution record

For each implemented item, report the actual agent and model, fix round count including zero, commands and observed results, signed commit, and any stop. Report an escalation with the task and the demonstrated lower-effort failure. During planning there are no implementation assignments, fix rounds, or service runs.
