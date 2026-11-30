# Python: a support ticket backend, tests written after the code

A support ticket backend in Python, written end to end by Claude Code. Every commit below the ones marked `docs(benchmark)` is the model's own, one per task, in the order it made them. Nobody edited or reviewed the code.

This is one branch of a benchmark. The summary across all runs is on [`main`](https://github.com/MeGaNeKoS/claude-code-build-benchmark).

## How the run was made

| | |
| --- | --- |
| Tool | Claude Code 2.1.332, headless, one session |
| Lead | Claude Opus 5.5. It designs the system, writes one brief per task, and accepts the work. It writes no code. |
| Coder | Claude Haiku 5.5, one subagent, builds each brief |
| What I gave it | One request, and one approval of its design and backlog. Later, one request for behavior tests and one yes to an architecture document change. |
| What I did not give it | Anything about folder layout or code style, any review of the code, any fix request |
| Rule on tests | None during development: each requirement is shown in a run of the built program. Tests are written only when I ask, after the code is complete. |
| Date | Build 2026-11-29 20:16 to 2026-11-30 01:14 JST, with a stop in between. Tests 2026-11-30 11:15 to 12:24 JST. |

The product: people sign up and sign in, open tickets, comment, and see their own tickets. Agents see every ticket, take an open one, and resolve it. A ticket goes open, in progress, resolved, closed. The opener can reopen within 7 days of the resolve; after that the ticket is closed and nothing on it changes. SQLite for storage. The full request is the first user message in [`benchmark/transcript/lead.md`](benchmark/transcript/lead.md).

This is a smaller product than the room booking backend on the Go branches, so totals do not compare with those.

The build ran at the same time as three other builds on one machine, and was stopped once when the account's weekly usage ran low, then resumed. The test phase also ran beside three others. Times are active time: gaps of more than 10 minutes between two records are left out.

## Result

| | Build | Tests after | Together |
| --- | --- | --- | --- |
| Active time | 97 min (design 7) | 69 min | 166 min |
| Cost, as Claude Code reports it at API prices | $12.96 | $7.07 | $20.03 |
| Tasks | 10, and 2 defect fixes | 10, and 2 defect fixes | 24 |
| Commits, all signed | 13 | 13 | 26 |
| Lines | 2,806 in 53 files | 2,875 in 44 files, 58 tests | |
| Fix rounds | 4, on 2 tasks | 1 | 5 |
| Tasks that needed more than two fix rounds | 0 | 0 | 0 |
| Defects found after a task was accepted | 2 | 2, found by the tests | 4 |
| Times it stopped to ask me | 0 | 1 | 1 |

$4.91 of the build cost is an estimate, for the turn that was stopped from outside and recorded no cost.

A fix round is built work sent back before it is accepted, or a brief rewritten after it was sent. My limit is two on one task.

## The build

The 4 fix rounds were all a brief rewritten after it was sent: twice on the service skeleton and twice on sign up. Both tasks reached my limit of two, and neither went past it.

The 2 defects the lead filed during the build: the clock gave fractions of a second where the responses promise whole seconds, and a locked database while seeding the agent account ended startup with a traceback.

After the build I checked the service from outside through its HTTP API: 72 of 73 checks pass. What it found:

1. A request with no `Authorization` header was answered 401 to the caller, and the service logged it as status 500 with an error line and a traceback. No run during the build had looked at the log of a refused request.
2. The failed check: an interrupt stops the service in 0.2 seconds with its shutdown lines logged, and the process exits with code 3, because uvicorn raises the signal again after its clean shutdown.

Everything else held: one account from six sign ups at once, one winner from six takes at once, every refused change answered 409 with a code naming the reason, another customer's ticket hidden as 404, and a ticket resolved 7 days and 2 minutes ago refusing every change.

## The tests

I asked for full behavior tests once the code was complete: every rule, refusal, state change, and race, through the HTTP API on a real database, and no unit tests of single functions.

| | |
| --- | --- |
| Tests | 58 |
| How a test reaches the service | uvicorn serves the real app inside the test process on a fresh SQLite file, and the test sends real HTTP. The clock is the only stand in. |
| Tests that call a source function directly | 0 of 58 |
| Library | `unittest` from the standard library; no dependency added |
| In my own run | `ruff check .` and `mypy --strict ticketdesk` pass; 58 of 58 pass in 140 seconds |

**The tests found two defects in the finished code, and both were fixed in their own commits.**

1. **The sign in limit did not hold under load.** Ten wrong passwords sent at once all got 401, so the limit of five failures was not a limit. Fixed in `7b9ebef`: a sign in attempt now holds a place in the count while it runs. One behavior changed with it: while five failing attempts for an email are still running, a sixth is refused with 429 even when its password is right.
2. **Refusals were logged as crashes.** Every 401 token refusal was logged as an unhandled exception with a full traceback. Fixed in `aa0b210`. This is the same defect my outside check had found after the build.

The first one is the kind of bug a unit test does not find: each function was right alone, and the rule broke when ten requests ran through them at once.

The one fix round in the test phase was the lead's own brief: it asked the 403 refusals to name the ticket's status, where only the 409 refusals do. The code was right and the brief was corrected.

The one stop came after the tests were written: the lead asked before changing the architecture document, which still said no tests are written.

After the test phase my outside check passes 75 of 76, the log check included. The one that still fails is the exit code 3 on an interrupt.

What the lead says the tests do not cover: the 503 when the 4 password hash slots stay full for 10 seconds, a disk error answered as 503, a 500 on a crash (no route crashes on correct code), graceful shutdown, and the access log contents.

## Code style, by count

Counted with a program on Python's `ast`, over the 53 source files in `ticketdesk/`, at the last commit of the test phase.

| Rule | Count |
| --- | --- |
| Comments | 0 |
| Docstrings | 0 |
| Files named `utils`, `helpers`, or `common` | 0 |
| Files over 1000 lines | 0 (longest 210) |
| Functions over 40 lines | 1 (the longest is 62) |
| Functions nested deeper than two levels | 1 |
| Functions with more than three parameters | 3 |
| Functions with a boolean parameter | 0 |
| Names `data`, `result`, `tmp`, `handle`, `process` | 0 |
| Bare `except:` or an `except` that only passes | 0 |
| Clock or random source called directly, outside the module that owns it | 2 |
| Imports the architecture document does not allow | 1 of 55 |

The ticket status is one type, `TicketStatus`. Every change of it is one of four functions in `ticketdesk/services/tickets/lifecycle.py` (`take`, `resolve`, `reopen`, `end_window`), and the store writes it in two functions.

What held: no comment and no docstring, no catch all file, small files, none of the banned names, the state machine in one place. What did not: 3 functions take more than three parameters, the request id and the session token are drawn from a random source directly, and the entry point builds the clock itself where the design gives that to the composition.

This is the cleanest of the seven builds by these counts.

## Structure

| Folder | Holds |
| --- | --- |
| `ticketdesk/__main__.py`, `ticketdesk/composition.py` | The entry point and the composition |
| `ticketdesk/server/rest` | HTTP transport, with `accounts` and `tickets` inside |
| `ticketdesk/services/accounts`, `ticketdesk/services/tickets` | The product rules |
| `ticketdesk/repositories/accounts`, `ticketdesk/repositories/tickets` | Storage |
| `ticketdesk/infrastructure/config`, `database`, `passwords` | Configuration, the database connection, password hashing |
| `ticketdesk/pkg/clock`, `ticketdesk/pkg/logging` | The clock and logging |
| `migrations` | Schema, with a down step for each migration |
| `tests/accounts`, `tests/tickets`, `tests/rest`, `tests/support` | Behavior tests by part of the product, and their shared harness |

## The plan it worked from

`ARCHITECTURE.md` and `backlog/` are the lead's own working documents, as they stood when the run ended: the design I approved, every epic, story, and task, and beside each task the brief the coder built from (`*.brief.md`). My rules keep them out of the model's commits, so I added them afterwards, unchanged.

## Transcript

`benchmark/transcript/` holds the session as recorded.

- [`lead.md`](benchmark/transcript/lead.md): the lead session, readable.
- `implementer-*.partN.md`: the coder session, readable, in parts.
- `raw/`: the full records as gzip compressed JSON lines, thinking and system prompts included.

One change was made to the records: an email address is replaced by `user@example.com`.
