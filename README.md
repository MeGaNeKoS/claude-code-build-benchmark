# Go, run 1: tests written together with the code

A room booking backend in Go, written end to end by Claude Code. Every commit below the ones marked `docs(benchmark)` is the model's own, one per task, in the order it made them. Nobody edited or reviewed the code.

This is one branch of a benchmark. The summary across all runs is on [`main`](https://github.com/MeGaNeKoS/claude-code-build-benchmark).

## How the run was made

| | |
| --- | --- |
| Tool | Claude Code 2.1.332, headless, one session |
| Lead | Claude Opus 5.5. It designs the system, writes one brief per task, and accepts the work. It writes no code. |
| Coder | Claude Haiku 5.5, one subagent, builds each brief |
| What I gave it | The request, one round of answers to its product questions, and one approval of its design and backlog |
| What I did not give it | Anything about folder layout or code style, any review of the code, any fix request |
| Rule on tests in this run | Each task writes its tests together with its code, test first |
| Date | 2026-11-29, 02:00 to 06:45 JST |

The product: rooms with a capacity and opening hours, bookings by one hour slot, a day view, cancel and reschedule, a waitlist with automatic promotion, and a CSV export for admins. SQLite for storage. The full request and my answers are the first user messages in [`benchmark/transcript/lead.md`](benchmark/transcript/lead.md).

The rules the model worked under are my Claude Code setup: a policy for the lead, a role file for the coder, and the skills in [claude-personal-workflows](https://github.com/MeGaNeKoS/claude-personal-workflows). The raw transcript holds them as the model saw them.

## Result

| | |
| --- | --- |
| Outcome | The whole backlog built: 31 feature tasks and 2 defect fixes |
| Total time | 4 h 54 min (design 17 min, build 4 h 33 min) |
| Cost, as Claude Code reports it at API prices | $29.24 (lead $21.51, coder $7.73) |
| Commits | 36, all signed |
| Code | 5,537 lines in 65 files |
| Tests | 15,528 lines in 199 files, 395 test functions |
| Test lines per code line | 2.8 |
| Fix rounds | 2, on 2 of 33 tasks, both caused by the brief |
| Tasks that needed more than two fix rounds | 0 |
| Defects found after a task was accepted | 2, each fixed as its own task |
| Times it stopped to ask me | 1, for a change to the architecture document |
| Gate rerun from outside after the run | Build, vet, and lint pass. The race tests pass in all 9 packages, in 7 min 50 s. |

A fix round is built work sent back before it is accepted, or a brief rewritten after it was sent. My limit is two on one task.

The headless wait limit cut this run off four times, and it was resumed each time. The build time includes that recovery.

## Where the build time went

| | Minutes |
| --- | --- |
| Build | 273 |
| Coder inside shell calls | 89 |
| Of that, inside `go test` | 80 |
| Coder waiting for the lead's next message | 77 |
| Coder reading, writing, and thinking | about 107 |
| Lead's own test runs | 35, over 33 runs |
| Whole suite runs by the coder | 43 runs, 31 minutes |
| **Tests executing, coder and lead together** | **115, which is 42% of the build** |

The coder ran a build, test, vet, or lint command 257 times. 52 of those runs, 20%, were a failure that then got fixed (a test failing again, a compile error, a lint finding). That count leaves out the planned first failure of a new test.

## Code style, by count

Counted with a Go program on `go/ast`, over the 65 source files, tests left out.

| Rule | Count |
| --- | --- |
| Comments (tool directives left out) | 0 |
| Files named `utils`, `helpers`, or `common` | 0 |
| Files over 1000 lines | 0 (longest 315) |
| Functions over 40 lines | 1 (the longest is 50) |
| Functions nested deeper than two levels | 1 |
| Functions with more than three parameters, `context.Context` left out | 12 |
| Functions with a boolean parameter | 0 |
| Names `data`, `result`, `tmp`, `handle`, `process` | 4 |
| Clock or random source called directly, outside the module that owns it | 5 |
| Discarded results | 1 |
| Imports the architecture document does not allow | 1 of 17 |

What held: no comment anywhere, no catch all file, small files, short functions. What did not: the limit of three parameters is broken in 12 functions, the request middleware reads the wall clock directly, and the booking store imports the accounts service against the design.

## Structure

The model chose this layout from the skill text alone.

| Folder | Holds |
| --- | --- |
| `cmd/server` | The entry point |
| `server/rest`, `server/schedule` | HTTP transport and the scheduled job |
| `services/accounts`, `services/booking` | The product rules |
| `repositories/accounts`, `repositories/booking` | Storage |
| `infrastructure/config`, `infrastructure/sqlite` | Configuration and the database connection |
| `migrations` | Schema |

Tests sit beside the code in this run. There is no separate composition folder; `cmd/server` wires the parts.

## What this run showed

1. The whole product was built with no human in the loop after the approval, and the gate (build, vet, lint, race tests) passed.
2. It took almost five hours. 42% of the build was tests executing, and the tests are 2.8 times the size of the code.
3. Two fix rounds in 33 tasks, and both came from the brief the lead wrote, not from the coder.
4. The lead printed or searched Go source 49 times through the shell, which is a code review under another name. The rules were changed before run 2, and it dropped to 3.

## The plan it worked from

`ARCHITECTURE.md` and `backlog/` are the lead's own working documents, as they stood when the run ended: the design I approved, every epic, story, and task, and beside each task the brief the coder built from (`*.brief.md`). My rules keep them out of the model's commits, so I added them afterwards, unchanged.

## Transcript

`benchmark/transcript/` holds the session as recorded.

- [`lead.md`](benchmark/transcript/lead.md): the lead session, readable.
- `implementer-*.partN.md`: the coder session, readable, in parts.
- `raw/`: the full records as gzip compressed JSON lines, thinking and system prompts included.

One change was made to the records: an email address is replaced by `user@example.com`.
