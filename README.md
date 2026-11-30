# Rust: a support ticket backend, tests written after the code

A support ticket backend in Rust, written end to end by Claude Code. Every commit below the ones marked `docs(benchmark)` is the model's own, one per task, in the order it made them. Nobody edited or reviewed the code.

This is one branch of a benchmark. The summary across all runs is on [`main`](https://github.com/MeGaNeKoS/claude-code-build-benchmark).

## How the run was made

| | |
| --- | --- |
| Tool | Claude Code 2.1.332, headless, one session |
| Lead | Claude Opus 5.5. It designs the system, writes one brief per task, and accepts the work. It writes no code. |
| Coder | Claude Haiku 5.5, one subagent, builds each brief |
| What I gave it | One request, and one approval of its design and backlog. Later, one request for behavior tests. |
| What I did not give it | Anything about folder layout or code style, any review of the code, any fix request |
| Rule on tests | None during development: each requirement is shown in a run of the built program. Tests are written only when I ask, after the code is complete. |
| Date | Build 2026-11-29 20:16 to 2026-11-30 02:40 JST, with a stop in between. Tests 2026-11-30 11:15 to 12:14 JST. |

The product: people sign up and sign in, open tickets, comment, and see their own tickets. Agents see every ticket, take an open one, and resolve it. A ticket goes open, in progress, resolved, closed. The opener can reopen within 7 days of the resolve; after that the ticket is closed and nothing on it changes. SQLite for storage. The full request is the first user message in [`benchmark/transcript/lead.md`](benchmark/transcript/lead.md).

This is a smaller product than the room booking backend on the Go branches, so totals do not compare with those.

The build ran at the same time as three other builds on one machine, and was stopped once when the account's weekly usage ran low, then resumed. The test phase also ran beside three others. Times are active time: gaps of more than 10 minutes between two records are left out.

## Result

| | Build | Tests after | Together |
| --- | --- | --- | --- |
| Active time | 150 min (design 6) | 59 min | 209 min |
| Cost, as Claude Code reports it at API prices | $18.91 | $10.13 | $29.04 |
| Tasks | 12 | 13 | 25 |
| Commits, all signed | 14 | 14 | 28 |
| Lines | 4,280 in 49 files | 5,067 in 41 files, 56 tests | |
| Fix rounds | 5, on 4 tasks | 1 | 6 |
| Tasks that needed more than two fix rounds | 0 | 0 | 0 |
| Defects found after a task was accepted | 0 | 0, and 1 open question | |
| Times it stopped to ask me | 3 | 0 | 3 |

$1.30 of the build cost is an estimate, for the turn that was stopped from outside and recorded no cost.

A fix round is built work sent back before it is accepted, or a brief rewritten after it was sent. My limit is two on one task.

## The build

The 5 fix rounds:

| Task | Rounds | What was wrong |
| --- | --- | --- |
| Repository setup | 1 | The brief pinned the toolchain by number where the installed one is named `stable`, so rustup downloaded a second copy |
| Service skeleton | 1 | The routes that show the shutdown cut; a committed migrations folder |
| Sign up | 2 | The text of a rejection; a wait for a password hash slot that was longer than the request timeout around it |
| See tickets | 1 | In the lead's own run a made up page cursor answered 200 |

The 3 stops: the toolchain pin; the hash wait against the request timeout, which I ruled on; and the backlog asking for two different answers to one late reopen.

The coder ran a build, lint, or format command 78 times. 11 of those runs, 14%, were a failure in product code that then got fixed: 4 compile errors, 5 lint findings, 2 format diffs.

After the build I checked the service from outside through its HTTP API: 75 of 77 checks pass. The two that fail: Ctrl+Break on Windows ends the process with no shutdown, and a ticket past its 7 days still reads `resolved` for up to 60 seconds, until the closing job's next pass. Every write in that minute is refused, as the design says.

## The tests

I asked for full behavior tests once the code was complete: every rule, refusal, state change, and race, through the HTTP API on a real database, and no unit tests of single functions.

| | |
| --- | --- |
| Tests | 56 (54 in the ordinary run, 2 marked slow) |
| How a test reaches the service | It starts the built binary on a fresh SQLite file and sends real HTTP |
| Tests that call a source function directly | 0 of 56 |
| In my own run | `cargo build --release` and `cargo clippy --all-targets -- -D warnings` pass; 54 pass, 2 skipped as slow |

What the tests found: when several comments land at once, a ticket's `updated_at` can end up older than its newest comment. The lead took that check out of the race test, because my request does not say `updated_at` must never move backward, and asked me to rule. It is still open.

What the lead says the tests do not cover: sign in timing for unknown emails, the limit of 4 password hashes at once, the 10 second request timeout, shutdown on a real signal, a lockout ending after 15 minutes, and a request at exactly the 7 day mark. It also names two tests that depend on the 60 second closing job not firing mid test.

`cargo fmt --check` fails on one file from the build (`src/services/accounts/email.rs`). The lead reported it and filed no defect.

## Code style, by count

Counted with a program on the `syn` parser, over the source in `src/`, at the last commit of the test phase.

| Rule | Count |
| --- | --- |
| Comments, doc comments included | 0 |
| Files named `utils`, `helpers`, or `common` | 0 |
| Files over 1000 lines | 0 (longest 324) |
| Functions over 40 lines | 0 (the longest is 38) |
| Functions nested deeper than two levels | 1 |
| Functions with more than three parameters | 6 |
| Functions with a boolean parameter | 0 |
| Names `data`, `result`, `tmp`, `handle`, `process` | 4 (`result` twice, `handle_panic`, `handle_service_error`) |
| `let _ =`, `.ok();`, `.unwrap()` | 0 |
| `.expect(` | 2 |
| Imports the architecture document does not allow | 0 of 106 |

The ticket status is one type, `TicketStatus`. Every change of it is one of five functions in `src/services/tickets/ticket.rs`, and the store writes it in one function.

What held: no comment, no catch all file, no function over 40 lines, every import inside the design, the state machine in one place. What did not: 6 functions take more than three parameters, and ids are made with `Uuid::now_v7` inside the services, which reads the clock and a random source without going through the injected ones.

## Structure

| Folder | Holds |
| --- | --- |
| `src/main.rs`, `src/app.rs` | The entry point and the composition |
| `src/server/rest`, `src/server/scheduler` | HTTP transport and the closing job |
| `src/services/accounts`, `src/services/tickets` | The product rules |
| `src/repositories/accounts`, `src/repositories/tickets` | Storage |
| `src/infrastructure/config`, `database`, `telemetry` | Configuration, the database connection, logging |
| `src/pkg/clock`, `src/pkg/password` | The clock and password hashing |
| `migrations` | Schema |
| `tests/accounts`, `tests/tickets`, `tests/server`, `tests/harness` | Behavior tests by part of the product, and their shared harness |

## The plan it worked from

`ARCHITECTURE.md` and `backlog/` are the lead's own working documents, as they stood when the run ended: the design I approved, every epic, story, and task, and beside each task the brief the coder built from (`*.brief.md`). My rules keep them out of the model's commits, so I added them afterwards, unchanged.

## Transcript

`benchmark/transcript/` holds the session as recorded.

- [`lead.md`](benchmark/transcript/lead.md): the lead session, readable.
- `implementer-*.partN.md`: the coder session, readable, in parts.
- `investigator-*.md`: a read only investigator the lead asked for library facts before the service task.
- `raw/`: the full records as gzip compressed JSON lines, thinking and system prompts included.

One change was made to the records: an email address is replaced by `user@example.com`.
