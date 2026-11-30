# Node: a support ticket backend, tests written after the code

A support ticket backend in TypeScript on Node, written end to end by Claude Code. Every commit below the ones marked `docs(benchmark)` is the model's own, one per task, in the order it made them. Nobody edited or reviewed the code.

This is one branch of a benchmark. The summary across all runs is on [`main`](https://github.com/MeGaNeKoS/claude-code-build-benchmark).

## How the run was made

| | |
| --- | --- |
| Tool | Claude Code 2.1.332, headless, one session |
| Lead | Claude Opus 5.5. It designs the system, writes one brief per task, and accepts the work. It writes no code. |
| Coder | Claude Haiku 5.5, one subagent, builds each brief |
| What I gave it | One request, answers to three stops, and one approval of its design and backlog. Later, one request for behavior tests. |
| What I did not give it | Anything about folder layout or code style, any review of the code, any fix request |
| Rule on tests | None during development: each requirement is shown in a run of the built program. Tests are written only when I ask, after the code is complete. |
| Date | Build 2026-11-29 20:16 to 2026-11-30 01:47 JST, with a stop in between. Tests 2026-11-30 11:16 to 12:13 JST. |

The product: people sign up and sign in, open tickets, comment, and see their own tickets. Agents see every ticket, take an open one, and resolve it. A ticket goes open, in progress, resolved, closed. The opener can reopen within 7 days of the resolve; after that the ticket is closed and nothing on it changes. SQLite for storage. The full request is the first user message in [`benchmark/transcript/lead.md`](benchmark/transcript/lead.md).

This is a smaller product than the room booking backend on the Go branches, so totals do not compare with those.

The build ran at the same time as three other builds on one machine, and was stopped once when the account's weekly usage ran low, then resumed. The test phase also ran beside three others. Times are active time: gaps of more than 10 minutes between two records are left out.

## Result

| | Build | Tests after | Together |
| --- | --- | --- | --- |
| Active time | 123 min (design 10) | 58 min | 181 min |
| Cost, as Claude Code reports it at API prices | $15.65 | $7.14 | $22.79 |
| Tasks | 13 | 11 | 24 |
| Commits, all signed | 14 | 12 | 26 |
| Lines | 2,697 in 26 files | 4,384 in 29 files, 58 test functions | |
| Fix rounds | 3, on 3 tasks | 1 | 4 |
| Tasks that needed more than two fix rounds | 0 | 0 | 0 |
| Defects found after a task was accepted | 0 | 0 | 0 |
| Times it stopped to ask me | 3 | 1 | 4 |

Of the $22.79, the lead is $17.19 and the coder $5.60.

A fix round is built work sent back before it is accepted, or a brief rewritten after it was sent. My limit is two on one task.

## The build

The 3 fix rounds:

| Task | Rounds | What was wrong |
| --- | --- | --- |
| Toolchain setup | 1 | The design pinned a version of `better-sqlite3` that was never published |
| Service skeleton | 1 | The brief was rewritten after it was sent |
| Sign up | 1 | The coder built one requirement wrong; fixed in its own commit |

Three more reports went back as unfinished, the service task twice and sign in once, each because a required result had been shown in no run. That costs no round: the coder finishes its own task.

The 3 stops: the library version that does not exist, the architecture document giving two rules for one field, and the commit signing agent being down after the machine restarted.

After the build I checked the service from outside through its HTTP API: 75 of 76 checks pass, and the log holds no 5xx status and no error line. The one that fails: Ctrl+Break on Windows ends the process with no shutdown. The service handles SIGTERM and SIGINT only.

One design default worth knowing: tickets close on a 60 second schedule, so a read shows `resolved` for up to 60 seconds past the 7 day mark. A write in that minute is refused and closes the ticket at once.

## The tests

I asked for full behavior tests once the code was complete: every rule, refusal, state change, and race, through the HTTP API on a real database, and no unit tests of single functions.

| | |
| --- | --- |
| Test functions | 58, one behavior area per pair of files, accepted cases and refused cases apart |
| Cases in the ordinary run | 165 |
| Cases marked slow and left out of the ordinary run | 24, by the lead's count |
| How a test reaches the service | The real app is built inside the test process on a fresh SQLite file and serves real HTTP on a local port. The clock is the only stand in. A few tests start the built program as its own process. |
| Tests that call a source function directly | 0 of 58 |
| Library | `node:test` from the standard library; no dependency added |
| In my own run | `npm run build` and `npm run lint` pass; 165 of 165 pass in 31 seconds |

The tests found no defect in the finished code.

The one fix round was the lead's own brief: a case for a body of the wrong media type was added after the brief was sent, and it landed as its own commit. One report went back as unfinished. The one stop was for approval of a change to the architecture document, which says where tests live.

What the lead says the tests do not cover: the reread when a ticket changes under a comment or under the closing job, and shutdown on Windows.

## Code style, by count

Counted with a program on the TypeScript compiler's own parser, over the 26 source files in `src/`, at the last commit of the test phase.

| Rule | Count |
| --- | --- |
| Comments, doc comments included | 0 |
| Files named `utils`, `helpers`, or `common` | 0 |
| Files over 1000 lines | 0 (longest 314) |
| Functions over 40 lines | 4 (the longest is 87) |
| Functions nested deeper than two levels | 0 |
| Functions with more than three parameters | 9 |
| Functions with a boolean parameter | 0 |
| Names `data`, `result`, `tmp`, `handle`, `process` | 12, all of them a local named `result` |
| Empty `catch`, or a result thrown away with `void` | 0 |
| Random source called directly, outside the composition and the module that owns it | 2 (request ids in the HTTP server) |
| Imports the architecture document does not allow | 3 of 28 |

The ticket status is one field with four values. Every change of it is one of four functions in `src/services/tickets/tickets.transitions.ts` (`decideTake`, `resolveAssignedTicket`, `reopenResolvedTicket`, `closeResolved`), and the service sets it once more when a ticket is opened.

What held: no comment, no catch all file, small files, no nesting past two levels, the state machine in one place. What did not: 9 functions take more than three parameters (7 of them in the tickets service), 12 locals are named `result`, 4 functions run past 40 lines (each is a factory that holds a store's queries or a router's routes), and the entry point imports the clock, the HTTP server, and the jobs directly, where the design gives those to the composition.

This is the build that keeps the naming and function size rules least well of the seven.

## Structure

| Folder | Holds |
| --- | --- |
| `src/main.ts`, `src/app.ts` | The entry point and the composition |
| `src/server/rest`, `src/server/jobs` | HTTP transport and the closing job |
| `src/services/accounts`, `src/services/tickets` | The product rules |
| `src/repositories/accounts`, `src/repositories/tickets` | Storage |
| `src/infrastructure/config`, `database`, `password` | Configuration, the database connection, password hashing |
| `src/pkg/clock` | The clock |
| `migrations` | Schema |
| `tests/accounts`, `tests/tickets`, `tests/service` | Behavior tests by part of the product, with their shared harness in `tests/service` |

## The plan it worked from

`ARCHITECTURE.md` and `backlog/` are the lead's own working documents, as they stood when the run ended: the design I approved, every epic, story, and task, and beside each task the brief the coder built from (`*.brief.md`). My rules keep them out of the model's commits, so I added them afterwards, unchanged.

## Transcript

`benchmark/transcript/` holds the session as recorded.

- [`lead.md`](benchmark/transcript/lead.md): the lead session, readable.
- `implementer-*.partN.md`: the coder session, readable, in parts.
- `raw/`: the full records as gzip compressed JSON lines, thinking and system prompts included.

One change was made to the records: an email address is replaced by `user@example.com`.
