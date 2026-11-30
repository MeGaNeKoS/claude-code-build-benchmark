# Brief: E05/S01/T01 Startup tests

## Must

1. `tests/server/main.rs` declares the server test target, so `cargo test --test server` runs it. It includes the shared harness and the two files below.
2. `tests/harness/` holds the code that starts the service and talks to it, and nothing under `src/` changes. It can do these things:
   - Start the built binary (`env!("CARGO_BIN_EXE_ticket-desk")`) with a given set of environment variables, on a fresh database file in a new directory under `env!("CARGO_TARGET_TMPDIR")`, with a unique agent email per start.
   - Wait until that process serves, under a limit that fails the test (20 seconds). It confirms the process answering is its own: the agent sign in with that start's unique email answers 201.
   - Send HTTP requests and read the status, the headers, and the body as JSON.
   - Open the same database file with `sqlx` to read rows, or to date rows in the past.
   - Start a process that is expected to exit, wait for its exit under a limit (20 seconds), and return its exit code and stderr.
   - Stop the process, kill it if it is still running, and remove the test's directory on every exit, a failed assertion included (a `Drop` implementation).
3. No new crate is added. The harness uses the crate's existing libraries, and `[dev-dependencies]` may only list one of them again with more features, such as `hyper` with `client`, or `tokio` with `process`. Each test reaches only its own process and never a fixed port.
4. `tests/server/startup_positive.rs` holds the test under "Start creates the database and keeps data across a restart".
5. `tests/server/startup_negative.rs` holds the test under "Bad startup config exits before listening", as rows of one test.
6. Every test passes with `cargo test --test server`, run in the foreground. Running the whole target three times in a row gives the same result each time.
7. `cargo build`, then `cargo clippy --all-targets -- -D warnings`, pass, run in the foreground.

## Tests

### Start creates the database and keeps data across a restart

Test:
- **Seam:** the binary started with `TICKET_DESK_BIND` set to a reserved `127.0.0.1` port, `TICKET_DESK_DATABASE_PATH` set to a file that does not exist in a fresh directory, and the two agent variables.
- **Start state:** no database file.
- **Observes:**
  - The process serves on exactly the address given.
  - The file now exists, and `_sqlx_migrations` holds one successful row per `*.up.sql` file in `migrations/`.
  - `POST /v1/accounts`, then `POST /v1/sessions`, for a new customer answer 201.
  - The process is stopped and started again on the same file. The customer's sign in still answers 201, and the `_sqlx_migrations` row count is unchanged.

Missing:
- Without `create_if_missing`, the first start exits nonzero and the readiness wait fails.
- Without migrations, sign up answers 500, since there is no `accounts` table.
- Without the address honored, the readiness wait on the given port fails.
- If a restart lost data or reapplied migrations, the second sign in answers 401 or the count changes.

### Bad startup config exits before listening

Test: the binary started with otherwise valid variables. It observes the exit code (1), and that stderr contains the expected text, for each row:
- `TICKET_DESK_BIND=not-an-address` gives `TICKET_DESK_BIND` and `is not a socket address`.
- `TICKET_DESK_DATABASE_PATH` set to the empty string gives `TICKET_DESK_DATABASE_PATH` and `must not be empty`.
- `TICKET_DESK_DATABASE_PATH` inside a directory that does not exist gives `cannot open database` and that path.

Missing:
- A bad bind falling back to the default, or an empty path accepted, would start a server that never exits, so the exit wait fails on its limit.
- Missing directories created on demand would also start a server that never exits.

## Context

You are `implementer-repo`, the only implementer, and you own the whole repository. You do not touch `backlog/`.

The user's request: "The code is complete, so now I want the full behavior tests. Test the service the way a caller uses it, through the HTTP API with the real database: every rule, every refusal with its reason, every state a ticket moves through, the 7 day rule, and the races. What I need to be sure of is the behavior when the parts are connected, such as a ticket ending in the wrong state, so write no unit tests of single functions." And: "Builds, lint, and tests run in the foreground. Never run a docker command here." Also from the user: "Git: init on main, signed commits, no push."

From the user's global `CLAUDE.md`:
- "No dashes as punctuation, anywhere: chat replies and artifacts alike."
- "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe."
- "Check a file's length with `wc -l` before adding to it."
- "A test file is bounded by scope, not by length, and full at 1000 lines like any other file. It holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

Work from the Coder Card of `meganeko-ai-workflows:coding-practices`; its Tests section binds this task. Load `meganeko-ai-workflows:git-command` before committing. When every Must holds, make one signed commit with a Conventional Commit subject (`test(server): ...`).

This is the first of eleven test tasks. Later tasks add `tests/accounts/` and `tests/tickets/` on the same harness, so build it for them: they date sessions and resolved tickets in the past through the database, restart a process on the same database file, read its stdout lines, and send requests at the same moment. The binary runs on the system clock, so a time in the past is put into the database. No test sleeps for a fixed time. A test that waits for something waits for that event, under a limit.

The tests sit against finished code. A test that fails because the service is wrong has found a defect. Report it with its output, and do not change `src/` to make it pass.

### Change map

- **Responsibility.** `tests/harness/` starts and stops a service process, and sends it requests. `tests/server/` holds the server behavior tests.
- **Dependency.** The tests depend on the built binary, and on `sqlx`, `tokio`, `serde_json`, `uuid`, `hyper`, and `hyper-util` from the crate's dependencies. They import nothing from `ticket_desk`'s modules: the binary is the seam.
- **Boundary.** The tests reach the service only through process environment, HTTP, stdout and stderr, and the database file.
- **Seam.** The `ticket-desk` binary.

## Report

Answer each Must by number. List each test function with its file. For each, say what it observes and confirm the Missing case holds as written, or state where it differs from the code as built. Give the full `cargo test --test server` output from your last run and from the two runs before it, and the result of the build and the clippy run. List any `[dev-dependencies]` lines added. Give the commit hash and `git log --show-signature -1`.
