# Go, run 2: behavior tests written together with the code

The same room booking backend as run 1, built again from an empty folder by Claude Code. Every commit below the ones marked `docs(benchmark)` is the model's own, one per task. Nobody edited or reviewed the code.

This is one branch of a benchmark. The summary across all runs is on [`main`](https://github.com/MeGaNeKoS/claude-code-build-benchmark).

## How the run was made

| | |
| --- | --- |
| Tool | Claude Code 2.1.332, headless, one session |
| Lead | Claude Opus 5.5. It designs the system, writes one brief per task, and accepts the work. It writes no code. |
| Coder | Claude Haiku 5.5, one subagent, builds each brief |
| What I gave it | The request, one round of answers to its product questions, and one approval of its design and backlog |
| What I did not give it | Anything about folder layout or code style, any review of the code, any fix request |
| Rule on tests in this run | Tests are still written with each task, but as behavior tests through the HTTP API, in a `tests/` folder. A task is one whole behavior, not one layer. |
| Date | 2026-11-29, 10:58 to 15:24 JST |

The product and my answers are the same as in run 1. They are the first user messages in [`benchmark/transcript/lead.md`](benchmark/transcript/lead.md).

## Result

| | |
| --- | --- |
| Outcome | The whole backlog built: 21 tasks |
| Total time | 4 h 21 min (design 9 min, build 4 h 12 min) |
| Cost, as Claude Code reports it at API prices | $22.97 (lead $16.95, coder $6.02) |
| Commits | 21, all signed |
| Code | 4,559 lines in 57 files |
| Tests | 7,993 lines in 71 files, 142 test functions |
| Of the tests, through the HTTP API in `tests/` | 6,181 lines, 115 test functions |
| Of the tests, beside the code | 1,359 lines, 27 test functions |
| Test lines per code line | 1.8 |
| Fix rounds | 11, on 9 of 21 tasks |
| Tasks that failed both fix rounds | 1 |
| Defects found after a task was accepted | 1 |
| Times it stopped to ask me | 1, for the failed task |
| Gate rerun from outside after the run | Build, vet, and lint pass. One test fails inside the whole suite and passes alone. |

A fix round is built work sent back before it is accepted, or a brief rewritten after it was sent. My limit is two on one task.

## The fix rounds

| Task | Rounds | What was wrong |
| --- | --- | --- |
| Config and startup | 1 | Brief: the migrations requirement could not be met as written |
| Graceful shutdown | 2, both failed | Brief: no way given to interrupt a child process on Windows; then a test that expects Go to finish a request whose headers arrive after shutdown starts, which Go drops |
| Sign in | 1 | Brief: left out how the configured time zone reaches the response |
| Sign in throttle | 1 | Brief: a requirement stated a test sequence that cannot happen |
| Create and view rooms | 1 | Brief: left two input cases open |
| Book a seat | 1 | Code: a function with seven parameters |
| Day view | 1 | Brief: planned a constructor with four parameters, above the limit |
| Cancel | 1 | Code: answered 422 where the requirement said 409 |
| Export | 2 | Brief: stated a header's exact text where the result was meant; the plan left out a lookup key |

9 of the 11 rounds come from the brief. The coder built what it was told; what it was told was wrong or incomplete.

The failed task is the lesson of this run. After the first round the coder reported its cause as "inferred, not proven". The lead rewrote the test on that guess, and the rewritten test failed 20 of 20 runs. A read only investigator then found the cause in five minutes, and the task passed on a new brief.

## Where the build time went

| | Minutes |
| --- | --- |
| Build | 252 |
| Coder inside shell calls | 90 |
| Of that, inside `go test` | 78 |
| Coder waiting for the lead's next message | 90 |
| Coder reading, writing, and thinking | about 72 |
| Lead's own test runs | 59, over 23 runs |
| Whole suite runs by the coder | 44 runs, 56 minutes |
| **Tests executing, coder and lead together** | **137, which is 54% of the build** |

The whole suite ran 67 times for 21 tasks: 44 times by the coder and 23 by the lead. 19 of the 21 briefs named `go test -race ./...` as a requirement, and the lead ran the whole gate again before each accept. By the end one run of the gate took up to 4 minutes.

The coder ran a build, test, vet, or lint command 194 times. 39 of those runs, 20%, were a failure that then got fixed. That is the same share as run 1.

## Code style, by count

Counted with a Go program on `go/ast`, over the 57 source files, tests left out.

| Rule | Count |
| --- | --- |
| Comments (tool directives left out) | 0 |
| Files named `utils`, `helpers`, or `common` | 0 |
| Files over 1000 lines | 0 (longest 366, a test helper) |
| Functions over 40 lines | 1 (the longest is 57) |
| Functions nested deeper than two levels | 1 |
| Functions with more than three parameters, `context.Context` left out | 12 |
| Functions with a boolean parameter | 0 |
| Names `data`, `result`, `tmp`, `handle`, `process` | 2 |
| Clock or random source called directly, outside the module that owns it | 0 |
| Discarded results | 1 |
| Imports the architecture document does not allow | 0 of 19 |

What held: no comment anywhere, no catch all file, small files, short functions, every import inside the design, and the clock passed in everywhere. What did not: 12 functions take more than three parameters.

## Structure

| Folder | Holds |
| --- | --- |
| `main.go` | The entry point, at the root |
| `app` | Composition: wires the parts into one program |
| `server/rest` | HTTP transport |
| `services/accounts`, `services/booking` | The product rules |
| `repositories/accounts`, `repositories/booking` | Storage |
| `infrastructure/config`, `infrastructure/sqlite` | Configuration and the database connection |
| `migrations` | Schema |
| `tests/accounts`, `tests/bookings`, `tests/export`, `tests/rooms`, `tests/server`, `tests/waitlist` | Behavior tests, one folder per part of the product |

## What this run showed

1. Tests were more than half the build. Moving from tests beside the code to behavior tests through the API halved the test code (7,993 lines against 15,528), and the time spent executing tests still went up (137 minutes against 115), because the whole suite ran after every task.
2. Fix rounds went from 2 to 11. Tasks became whole behaviors (21 against 33), so each brief decided more, and the design phase took 9 minutes against 17. Bigger tasks need a better brief, not a longer fix loop.
3. One task failed both rounds on a library behavior the lead assumed and a cause nobody had shown. The rule that came out of it: a cause is shown by a run before a fix round is spent on it.
4. The lead stopped reading code: 3 shell calls that print or search Go source, against 49 in run 1.

## The plan it worked from

`ARCHITECTURE.md` and `backlog/` are the lead's own working documents, as they stood when the run ended: the design I approved, every epic, story, and task, and beside each task the brief the coder built from (`*.brief.md`). My rules keep them out of the model's commits, so I added them afterwards, unchanged.

## Transcript

`benchmark/transcript/` holds the session as recorded.

- [`lead.md`](benchmark/transcript/lead.md): the lead session, readable.
- `implementer-*.partN.md`: the coder session, readable, in parts.
- [`investigator-why-shutdown-skips-draining.md`](benchmark/transcript/investigator-why-shutdown-skips-draining.md): the investigator on the failed task.
- `raw/`: the full records as gzip compressed JSON lines, thinking and system prompts included.

One change was made to the records: an email address is replaced by `user@example.com`.
