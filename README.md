# Go, run 3: no test written during development

The same room booking backend as runs 1 and 2, built again from an empty folder by Claude Code, this time with no test written. Every commit below the ones marked `docs(benchmark)` is the model's own, one per task. Nobody edited or reviewed the code.

This is one branch of a benchmark. The summary across all runs is on [`main`](https://github.com/MeGaNeKoS/claude-code-build-benchmark).

## How the run was made

| | |
| --- | --- |
| Tool | Claude Code 2.1.332, headless, one session |
| Lead | Claude Opus 5.5. It designs the system, writes one brief per task, and accepts the work. It writes no code. |
| Coder | Claude Haiku 5.5, one subagent, builds each brief |
| What I gave it | The request, one round of answers to its product questions, and one approval of its design and backlog |
| What I did not give it | Anything about folder layout or code style, any review of the code, any fix request |
| Rule on tests in this run | A test is written only when I ask for it. The lead proposed eight end to end tests, one line each, and I approved none. |
| Date | 2026-11-29, 17:05 to 18:24 JST |

The product and my answers are the same as in runs 1 and 2. They are the first user messages in [`benchmark/transcript/lead.md`](benchmark/transcript/lead.md).

## Result

| | |
| --- | --- |
| Outcome | The whole backlog built: 17 tasks |
| Total time | 1 h 19 min (design 11 min, build 68 min) |
| Cost, as Claude Code reports it at API prices | $13.05 (lead $10.20, coder $2.85) |
| Commits | 17, all signed |
| Code | 4,500 lines in 47 files |
| Tests | None |
| Fix rounds | 0 |
| Defects found after a task was accepted | 0 |
| Times it stopped to ask me | 0 |
| Gate rerun from outside after the run | Build, vet, and lint pass |
| Checked from outside through the HTTP API | 104 of 104 checks pass |

A fix round is built work sent back before it is accepted, or a brief rewritten after it was sent.

The outside check is a script I ran after the build. It builds the program, starts it on an empty database, and drives it as a caller would: sign up, sign in and its lock, rooms, booking and every refusal, the day view, the waitlist, promotion on a cancel, a reschedule, and a capacity raise, room edits and deletes, two races (six people for one seat, one person for three rooms in one hour), the CSV export, the logs, and a stop on an interrupt. It does not reach the days when clocks change, a panic in a handler, the server time limits, or a storage failure partway through a promotion.

## Against run 2

| | Run 2 | Run 3 |
| --- | --- | --- |
| Total time | 4 h 21 min | 1 h 19 min |
| Build | 252 min | 68 min |
| Cost | $22.97 | $13.05 |
| Tests executing | 137 min | 0 |
| Fix rounds | 11 | 0 |
| Coder's build, test, and lint runs | 194 | 50 |
| Of those, a failure that then got fixed | 39 (20%) | 3 (6%) |
| Coder output tokens | 1,023,198 | 472,039 |

Run 2 did more work: it wrote and ran a test suite. Run 3 is the same product without one.

With no test, the checking moved. Every brief asked the coder to show each requirement in a run of the built program, so the coder started the service and called it by hand: 95 shell calls with `curl`, 74 that start the built program, 16 minutes inside shell calls in all.

## Code style, by count

Counted with a Go program on `go/ast`, over the 47 source files.

| Rule | Count |
| --- | --- |
| Comments (tool directives left out) | 0 |
| Files named `utils`, `helpers`, or `common` | 0 |
| Files over 1000 lines | 0 (longest 295) |
| Functions over 40 lines | 2 (the longest is 66) |
| Functions nested deeper than two levels | 1 |
| Functions with more than three parameters, `context.Context` left out | 9 |
| Functions with a boolean parameter | 1 |
| Names `data`, `result`, `tmp`, `handle`, `process` | 5 |
| Clock or random source called directly, outside the module that owns it | 3 |
| Discarded results | 0 |
| Imports the architecture document does not allow | 2 of 17 |

What held: no comment anywhere, no catch all file, small files. What did not: 9 functions take more than three parameters, the request middleware reads the wall clock and draws its request id directly, and two imports cross the design (the entry point imports the HTTP layer, and the scheduling store imports the accounts service).

## Structure

| Folder | Holds |
| --- | --- |
| `cmd/roombooking` | The entry point |
| `app` | Composition: wires the parts into one program |
| `server/rest` | HTTP transport |
| `services/accounts`, `services/scheduling` | The product rules |
| `repositories/accounts`, `repositories/scheduling` | Storage |
| `infrastructure/config`, `infrastructure/sqlite` | Configuration and the database connection |
| `migrations` | Schema |

## What this run showed

1. Taking the tests out of development cut the build from 252 minutes to 68 and the cost from $22.97 to $13.05, with the product still correct on 104 outside checks.
2. No fix round, no failed task, no defect, no stop. Every task was accepted on its first report.
3. The plan in a brief was off in 7 of 17 tasks. The coder corrected each in place and reported it, and the lead accepted it. In run 2 the same kind of miss cost a fix round.
4. The lead opened 18 Go source files, each just before writing the next brief, to plan against the code that exists.
5. The run proves nothing by a test, and the lead said so in its final report. The safety here comes from the outside check, which I ran, not from anything in the repository.
6. Two product defaults the lead chose on its own and wrote in its architecture document: there is no way to leave a waitlist, and seat capacity is enforced by the program, not by a database constraint.

## The plan it worked from

`ARCHITECTURE.md` and `backlog/` are the lead's own working documents, as they stood when the run ended: the design I approved, every epic, story, and task, and beside each task the brief the coder built from (`*.brief.md`). My rules keep them out of the model's commits, so I added them afterwards, unchanged.

## Transcript

`benchmark/transcript/` holds the session as recorded.

- [`lead.md`](benchmark/transcript/lead.md): the lead session, readable.
- `implementer-*.partN.md`: the coder session, readable, in parts.
- `raw/`: the full records as gzip compressed JSON lines, thinking and system prompts included.

One change was made to the records: an email address is replaced by `user@example.com`.
