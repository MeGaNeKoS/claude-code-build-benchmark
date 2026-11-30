# Go, run 4: no test during the build, behavior tests after

The same room booking backend as runs 1 to 3, built again from an empty folder by Claude Code with no test, then given behavior tests when I asked for them. Every commit below the ones marked `docs(benchmark)` is the model's own, one per task, in the order it made them. Nobody edited or reviewed the code.

This is one branch of a benchmark. The summary across all runs is on [`main`](https://github.com/MeGaNeKoS/claude-code-build-benchmark).

## How the run was made

| | |
| --- | --- |
| Tool | Claude Code 2.1.332, headless, one session |
| Lead | Claude Opus 5.5. It designs the system, writes one brief per task, and accepts the work. It writes no code. |
| Coder | Claude Haiku 5.5, one subagent, builds each brief |
| What I gave it | The request, one round of answers to its product questions, one approval of its design and backlog, and answers to two stops. Later, one request for behavior tests. |
| What I did not give it | Anything about folder layout or code style, any review of the code, any fix request |
| Rule on tests | None during development: each requirement, the failure cases included, is shown in a run of the built program. Tests are written only when I ask, after the code is complete. |
| Date | Build 2026-11-29 20:09 to 2026-11-30 02:27 JST, with a stop in between. Tests 2026-11-30 10:17 to 14:05 JST. |

The product and my answers are the same as in runs 1 to 3. They are the first user messages in [`benchmark/transcript/lead.part1.md`](benchmark/transcript/lead.part1.md).

The build ran at the same time as three other builds on one machine. It was stopped once when the account's weekly usage ran low, and the machine restarted once, which lost one report. The test phase ran beside three others for its first two hours. Times are active time: gaps of more than 10 minutes between two records are left out.

## Result

| | Build | Tests after | Together |
| --- | --- | --- | --- |
| Active time | 171 min (design 6) | 229 min | 400 min |
| Cost, as Claude Code reports it at API prices | $23.27 | $14.13 | $37.40 |
| Tasks | 18, and 2 defect fixes | 18 | 38 |
| Commits, all signed | 22 | 19 | 41 |
| Lines | 4,704 in 48 files | 6,500 in 60 files, 159 test functions | |
| Fix rounds | 5, on 4 tasks | 3, on 3 tasks | 8 |
| Tasks that needed more than two fix rounds | 0 | 0 | 0 |
| Reports sent back as unfinished | 5 | 0 | 5 |
| Defects found after a task was accepted | 2 | 0 | 2 |
| Times it stopped to ask me | 2 | 0 | 2 |

Of the $37.40, the lead is $27.45 and the coder $9.95. $0.95 of the build cost is an estimate, for the turn that was stopped from outside and recorded no cost.

A fix round is built work sent back before it is accepted, or a brief rewritten after it was sent. My limit is two on one task.

## The build

All 5 fix rounds were a brief rewritten after it was sent:

| Task | Rounds | What was wrong |
| --- | --- | --- |
| Service skeleton | 1 | The plan ran migrations before any table existed |
| Admin account | 1 | A requirement exported the accounts service from the program |
| Create and read rooms | 2 | Where weekday names are converted; null and unknown weekday keys left open |
| Book a slot | 1 | One planned function |

The 5 reports sent back as unfinished each lacked a run for one required result: a port in use, a reschedule by the admin, a waitlist join for a deleted room, promotion on a reschedule, a delete racing a booking. That costs no round: the coder finishes its own task.

The 2 defects the lead filed: the request middleware read the wall clock where the design passes a clock in, and an export the caller aborted mid stream was logged as a handler panic.

The 2 stops: the coder's `go install` overwrote a lint binary shared by the whole machine, because the brief named the install folder from memory; and the backlog asked the first story for a migration runner before any table existed.

After the build I checked the service from outside through its HTTP API: 118 of 119 checks pass. The log holds no 5xx status and no error line, six people racing for one seat give one booking, and an interrupt stops the service with exit code 0. The one failed check asks for more than my request did: a locked sign in answers 429 with no `Retry-After` header.

### Against run 3

The same product, also built with no test.

| | Run 3 | Run 4, the build |
| --- | --- | --- |
| Build | 68 min | 166 min |
| Cost | $13.05 | $23.27 |
| Fix rounds | 0 | 5 |
| Messages from the lead to the coder | 17 | 32 |
| Coder shell calls | 276, taking 16 min | 646, taking 50 min |
| Of them with `curl` | 95 | 216 |
| Of them starting the built program | 67 | 125 |
| Coder file reads, and how many were of a file read before | 95, 34 | 193, 111 |
| My checks from outside | 104 of 104 | 118 of 119 |

Two things differ. Run 3 had the machine alone; in run 4 a build or lint run took 13.7 seconds on average against 6.5. And run 4 worked under a stricter rule: every failure case had to be shown in a run. Where the program could not be driven into a failure from outside, the coder wrote scratch code to force it: 44 scratch files, none committed. Of the 92 extra minutes, 34 are the coder's shell calls. The rest is model time over about twice the messages and calls.

After this run the rule was narrowed: a result only a changed program could show gets no run.

## The tests

I asked for full behavior tests once the code was complete: every rule, refusal, state change, and race, through the HTTP API on a real database, and no unit tests of single functions.

| | |
| --- | --- |
| Test functions | 159, in 60 files, 6,500 lines (the shared harness is 994 of them) |
| How a test reaches the service | It builds the program through the composition on a fresh SQLite file and sends HTTP. The clock and the job timer are the only stand ins. |
| What the tests import from the product | `app` and `infrastructure/config`, nothing else |
| Product change the tests needed | One: the composition now takes the clock and the job timer from its caller |
| In my own run | `go build`, `go vet`, and the lint pass. `go test -race ./...` passes in all 7 test packages, in 9 min 29 s. |

The tests found no defect in the finished code. After the test phase my check from outside gives the same result as before it: 118 of 119.

The 3 fix rounds were all the lead's own brief: the room creation tests left out criteria of the feature, the waitlist tests asked for a refusal the product can never give, and the export tests required a file name without quotes where both forms mean the same.

### Where the time went

| | |
| --- | --- |
| Test phase | 229 min |
| With a `go test` run going | 177 min, 77% |
| Test runs by the coder | 69, taking 95 min |
| Of those, with a failing test | 14, none of them a product defect |
| Test runs by the lead | 27, taking 119 min summed |
| Longest single test run | 24.9 min |
| Runs with the race detector | 34 of 96, taking 194 of 214 min |

The suite runs under Go's race detector. By the lead's last run, the packages took 518 seconds (bookings), 378 (waitlist), 304 (rooms), 201 (export), 181 (accounts), 87 (housekeeping), and 16 (service): 28 minutes in sum.

The race detector is what makes it slow. In my own run the whole suite takes 9 min 29 s with the race detector and 49 seconds without it. In the test phase, 34 of the 96 test runs used it, and those 34 took 194 of the 214 minutes spent inside test runs.

The lead broke one of my rules here. I had asked for tests in the foreground. During the waitlist story it started three race runs at once, one passed the 10 minute limit of a foreground command, and it finished in the background. The lead reported that itself.

What the lead says the tests do not cover: the shutdown path, a panic in a handler, a housekeeping step that fails, an export stream that breaks after the first byte, and a join answering `already_waiting` before `seats_available`, which no request can reach. It also says one test is weaker than its brief (the refused cancel test only catches a promotion that ignores capacity), and that what each test would see with its behavior missing comes from reading the code: nobody broke the product to watch a test fail.

## Code style, by count

Counted with a Go program on `go/ast`, over the 48 source files, tests left out, at the last commit of the test phase.

| Rule | Count |
| --- | --- |
| Comments (tool directives left out) | 0 |
| Files named `utils`, `helpers`, or `common` | 0 |
| Files over 1000 lines | 0 (longest 366) |
| Functions over 40 lines | 1 (the longest is 43) |
| Functions nested deeper than two levels | 0 |
| Functions with more than three parameters, `context.Context` left out | 12 |
| Functions with a boolean parameter | 0 |
| Names `data`, `result`, `tmp`, `handle`, `process` | 27 (19 HTTP handlers named `handle...`, 8 locals named `result`) |
| Clock or random source called directly, outside the module that owns it | 2 (the request id in the HTTP middleware, a shutdown timer in the entry point) |
| Discarded results | 0 |
| Imports the architecture document does not allow | 0 of 19 |

What held: no comment anywhere, no catch all file, small files, the shortest functions of the four Go runs, no nesting past two levels, every import inside the design. What did not: 12 functions take more than three parameters, the same count as runs 1 and 2, and 19 HTTP handlers carry the banned word `handle` in their name, against one such name in the three earlier runs together.

## Structure

| Folder | Holds |
| --- | --- |
| `cmd/roombooking` | The entry point |
| `app` | Composition: wires the parts into one program |
| `server/rest`, `server/jobs` | HTTP transport and the scheduled job |
| `services/accounts`, `services/scheduling` | The product rules |
| `repositories/accounts`, `repositories/scheduling` | Storage |
| `infrastructure/config`, `infrastructure/sqlite` | Configuration and the database connection |
| `migrations` | Schema |
| `tests/accounts`, `tests/bookings`, `tests/export`, `tests/housekeeping`, `tests/rooms`, `tests/service`, `tests/waitlist`, `tests/harness` | Behavior tests by part of the product, and their shared harness |

## What this run showed

1. A second build of the product with no test also came out right: 118 of 119 checks from outside, and 159 behavior tests written afterwards found no defect in it.
2. Tests after the code were not cheap in Go. The test phase took 229 minutes against 171 for the build, and a test run was going for 77% of it. Build and tests together took 400 minutes, more than run 1 (294) or run 2 (261), which wrote their tests during the build on a machine they had alone.
3. The time is in running the suite, not writing it, and almost all of it is the race detector: 49 seconds for the suite without it, 9 min 29 s with it, and 34 runs with it.
4. All 8 fix rounds came from the brief the lead wrote. None came from the code.
5. Showing every failure case in a run, with no test, pushed the coder into writing scratch code to force failures. That rule was narrowed after this run.

## The plan it worked from

`ARCHITECTURE.md` and `backlog/` are the lead's own working documents, as they stood when the run ended: the design I approved, every epic, story, and task, and beside each task the brief the coder built from (`*.brief.md`). My rules keep them out of the model's commits, so I added them afterwards, unchanged.

## Transcript

`benchmark/transcript/` holds the session as recorded.

- [`lead.part1.md`](benchmark/transcript/lead.part1.md) and [`lead.part2.md`](benchmark/transcript/lead.part2.md): the lead session, readable, in two parts.
- `implementer-*.partN.md`: the coder session, readable, in parts.
- `raw/`: the full records as gzip compressed JSON lines, thinking and system prompts included.

One change was made to the records: an email address is replaced by `user@example.com`.
