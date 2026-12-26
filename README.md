# Can Claude Code build a backend alone? Seven builds, measured

I gave Claude Code one request and one approval, then let it design, build, and commit a backend service with nobody reading the code. I did that seven times and measured each run: the time, the cost, how often work had to be redone, and whether the code kept my style with no review.

Each run is a branch of this repository. A branch holds the code exactly as the model committed it, the design and the backlog the model wrote for itself, the full session transcripts, and an analysis of that run.

Five more builds of the same products were made by OpenAI's Codex, and have [their own section](#the-same-requests-built-by-codex). Every other number on this page is about the seven by Claude Code.

For months this way of working had felt slow to me, and I could not say why. These runs say why.

## The short version

1. **It can build the whole thing.** All seven builds reached the end of their backlog: 182 tasks, 195 signed commits, about 29,000 lines of code and 42,000 lines of tests. One task of the 182 failed both of its allowed fix rounds.
2. **Without tests in the loop it is fast.** The same room booking backend took 4 h 54 min and 4 h 21 min with tests written alongside the code, and 1 h 19 min with none. That build passed 104 of 104 checks I ran against its API afterwards.
3. **That is why it felt slow.** With tests written during development, 42% and 54% of the build was tests executing. In run 2 the whole suite ran 67 times for 21 tasks.
4. **Moving the tests after the code did not make them cheap.** Behavior tests written after the code took about an hour for each of three small services. For the Go service they took 3 h 49 min, and a test run was going for 77% of that. Build plus tests after came to 6 h 40 min in Go, longer than either run with tests during, on a machine that run shared with three other builds. Nearly all of that test time is Go's race detector: the suite takes 49 seconds without it and 9 min 29 s with it.
5. **The time goes to running tests, not to writing them.** The suite gets run after every task, by the coder and again by the lead. Every minute the suite takes is paid dozens of times.
6. **Behavior tests found what the build missed.** In the Python service, ten wrong passwords sent at once all got through a limit of five. Every function was right alone. No test of a single function would have found it.
7. **Most of my code style holds with nobody checking.** Seven builds, four languages, zero comments, zero catch all files, no file over 366 lines, the same folder layout every time. One rule is broken in every build: no more than three parameters to a function.
8. **When work had to be redone, the instructions were wrong, not the code.** 33 of the 36 fix rounds came from the brief the lead model wrote. 3 came from code the coder model wrote.
9. **The lead is the cost.** The seven runs cost $174.52 at API prices, and 73% to 78% of each run is the lead.

## How a run works

| | |
| --- | --- |
| Tool | Claude Code 2.1.332, headless, one session per run |
| Lead | Claude Opus 5.5. It writes an architecture document and a backlog, then one brief per task, and accepts or returns the work. It writes no code. |
| Coder | Claude Haiku 5.5, one subagent. It builds each brief and commits. |
| Me | One request in a paragraph, answers to the lead's product questions, and one approval of the design and the backlog. After that I answer only when it stops to ask. |
| Review | None. Nobody reads the code, before or after. The lead accepts a task on its own run of the build and the lint, and on a report that shows each requirement in a run of the program. |
| Fix round | Built work sent back before it is accepted, or a brief rewritten after it was sent. The limit is two on one task. |

The request says what the product does. It says nothing about folders, layers, naming, or style. Those come from my Claude Code setup: a policy for the lead, a role file for the coder, and the skills in [claude-personal-workflows](https://github.com/MeGaNeKoS/claude-personal-workflows). The raw transcripts hold every rule as the model saw it.

The rules changed between runs. That was the purpose: run, measure, change the rules, run again.

## The runs

### Room booking, in Go, four times

Rooms with a capacity and opening hours, bookings by one hour slot, a day view, cancel and reschedule, a waitlist with automatic promotion, a CSV export for admins, SQLite.

| | [`go-run-1`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/go-run-1) | [`go-run-2`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/go-run-2) | [`go-run-3`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/go-run-3) | [`go-run-4`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/go-run-4) |
| --- | --- | --- | --- | --- |
| Rule on tests | With each task, test first, beside the code | With each task, behavior tests through the API | None | None during the build. Behavior tests after, when I asked. |
| Time | 4 h 54 min | 4 h 21 min | 1 h 19 min | Build 2 h 51 min, tests 3 h 49 min |
| Cost | $29.24 | $22.97 | $13.05 | Build $23.27, tests $14.13 |
| Tasks | 33 | 21 | 17 | 20, then 18 for the tests |
| Code | 5,537 lines | 4,559 lines | 4,500 lines | 4,709 lines |
| Tests | 15,528 lines, 395 test functions | 7,993 lines, 142 | None | 6,500 lines, 159 |
| Fix rounds | 2 | 11 | 0 | 5, then 3 |
| Tasks that failed both fix rounds | 0 | 1 | 0 | 0 |
| Times it stopped to ask me | 1 | 1 | 0 | 2 |
| Defects found after a task was accepted | 2 | 1 | 0 | 2 |
| My checks through the API after the build | Not run | Not run | 104 of 104 | 118 of 119 |

### Support tickets, in Rust, Python, and Node

Sign up and sign in, tickets with comments, agents who take and resolve them, a 7 day window to reopen, then closed for good, SQLite. A smaller product than room booking, so these totals do not compare with the Go ones.

| | [`rust`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/rust) | [`python`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/python) | [`node`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/node) |
| --- | --- | --- | --- |
| Build, with no test | 150 min, $18.91 | 97 min, $12.96 | 123 min, $15.65 |
| Behavior tests after | 59 min, $10.13 | 69 min, $7.07 | 58 min, $7.14 |
| Tasks | 12, then 13 | 12, then 12 | 13, then 11 |
| Code | 4,280 lines | 2,806 lines | 2,697 lines |
| Tests | 5,067 lines, 56 test functions | 2,875 lines, 58 | 4,384 lines, 58 |
| Fix rounds | 5, then 1 | 4, then 1 | 3, then 1 |
| Times it stopped to ask me | 3 | 0, then 1 | 3, then 1 |
| Defects the lead found during the build | 0 | 2 | 0 |
| Defects the tests found | 0, and 1 open question | 2 | 0 |
| My checks through the API after the build | 75 of 77 | 72 of 73 | 75 of 76 |

### Read the times with care

Runs 1, 2, and 3 each had the machine to itself, and their time is the clock from the first message to the last.

Run 4 and the three ticket services ran four at a time on one machine, in the build and again in the test phase. They were stopped once when the account's weekly usage ran low, and resumed. Their time is active time: gaps of more than 10 minutes between two records are left out.

Run 4 also worked under a stricter rule than run 3: every requirement, the failure cases included, had to be shown in a run of the built program before a task was accepted. Run 3 and run 4 built the same product with no test in 68 and 166 minutes. How much of that gap is the rule and how much is the shared machine, I did not measure.

Every number here is one run. I did not repeat any of them, so I cannot say how much two runs under the same rules would differ.

## Why it felt slow

Run 1 wrote a test before each piece of code. Run 2 wrote behavior tests with each task. In both, the model did what a careful developer does: after every change, run the tests.

| | Run 1 | Run 2 | Run 3 |
| --- | --- | --- | --- |
| Build | 273 min | 252 min | 68 min |
| Tests executing, coder and lead together | 115 min, 42% | 137 min, 54% | 0 |
| Whole suite runs by the coder | 43 | 44 | 0 |
| Test runs by the lead | 33 | 23 | 0 |
| Coder's build, test, and lint runs | 257 | 194 | 50 |
| Of those, a failure that then got fixed | 52 | 39 | 3 |
| Test lines for each line of code | 2.8 | 1.8 | 0 |

Run 2 halved the test code by testing behavior through the API, and the time spent executing tests still went up, because the whole suite ran after every task and the suite kept growing. By the end one run of it took four minutes.

Run 3 wrote no test. Each brief asked the coder to show every requirement in a run of the built program, so the coder started the service and called it with `curl`. The build took 68 minutes, with no fix round, no stop, and no defect. Afterwards I drove the service through its API with a script of my own: sign up, the sign in lock, every booking refusal, the waitlist and its promotions, two races, the export, the logs, a stop on an interrupt. 104 of 104 checks passed.

## Tests after the code

Run 3 proves nothing by a test that lives in the repository. So in the last four builds I asked for the tests once the code was complete: full behavior tests through the HTTP API on a real database, every rule, every refusal, every state change, and the races, with no unit tests of single functions.

| | `go-run-4` | `rust` | `python` | `node` |
| --- | --- | --- | --- | --- |
| Time | 229 min | 59 min | 69 min | 58 min |
| Of it, with a test run going | 177 min, 77% | 24 min, 41% | 45 min, 65% | 18 min, 31% |
| Test runs, coder and lead | 96 | 51 | 48 | 37 |
| Cost | $14.13 | $10.13 | $7.07 | $7.14 |
| Test functions | 159 | 56 | 58 | 58 |
| Tests that call a source function directly | 0 | 0 | 0 | 0 |
| Fix rounds | 3 | 1 | 1 | 1 |
| Defects found in the finished code | 0 | 0, and 1 open question | 2 | 0 |

What they found:

1. **Python: the sign in limit did not hold under load.** Ten wrong passwords sent at once all got an answer of 401, so the limit of five failures was not a limit. Each function was right alone, and the rule broke when ten requests ran through them together.
2. **Python: refusals were logged as crashes.** Every request with a missing or wrong token was answered 401 and logged as an unhandled exception with a traceback. My own check from outside had found the same thing after the build.
3. **Rust: an open question.** When several comments land at once, a ticket's `updated_at` can end up older than its newest comment. My request never said it must not.

All six fix rounds in the test phases came from the lead's own brief: a case it left out, or a test it asked for something the product, correctly, does not do.

The Go test phase is the warning. The coder ran tests 69 times and the lead 27 times, and a test run was going for 177 of the 229 minutes. The suite itself is not slow: in my own run it takes 49 seconds. Under Go's race detector it takes 9 min 29 s. 34 of the 96 test runs used the race detector, and those 34 took 194 of the 214 minutes spent inside test runs.

So tests after the code did not give me a faster total in Go: 6 h 40 min for build and tests, against 4 h 21 min and 4 h 54 min with tests during. Run 4 shared its machine and the earlier runs did not, so this is not a clean comparison. What tests after did give me:

1. Working software early. The service existed, and passed my checks from outside, before any test was written.
2. Tests of the right thing. All 331 test functions in the four test phases go through the API. None calls a single function.
3. Far fewer fix rounds than writing tests during: 6 in 52 test tasks, against 11 in 21 tasks in run 2.

## Does the code keep a style nobody checks?

Counted by a program on each language's own parser, over the source files, tests left out.

| Rule | `go-run-1` | `go-run-2` | `go-run-3` | `go-run-4` | `rust` | `python` | `node` |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Comments | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| Files named `utils`, `helpers`, or `common` | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| Longest file, in lines | 315 | 366 | 295 | 366 | 324 | 210 | 314 |
| Longest function, in lines | 50 | 57 | 66 | 43 | 38 | 62 | 87 |
| Functions over 40 lines | 1 | 1 | 2 | 1 | 0 | 1 | 4 |
| Functions nested deeper than two levels | 1 | 1 | 1 | 0 | 1 | 1 | 0 |
| Functions with more than three parameters | 12 | 12 | 9 | 12 | 6 | 3 | 9 |
| Functions with a boolean parameter | 0 | 0 | 1 | 0 | 0 | 0 | 0 |
| Names `data`, `result`, `tmp`, `handle`, `process` | 4 | 2 | 5 | 27 | 4 | 0 | 12 |
| Clock or random source called directly, outside its owner | 5 | 0 | 3 | 2 | 4 | 2 | 2 |
| Imports the architecture document does not allow | 1 of 17 | 0 of 19 | 2 of 17 | 0 of 19 | 0 of 106 | 1 of 55 | 3 of 28 |

In Go the parameter count leaves out `context.Context`.

**What holds everywhere.** No comment in about 29,000 lines: the code has to explain itself through names, and it was written that way with nobody enforcing it. No catch all file. Small files. Short functions, with a handful of exceptions. In the three ticket services the status is one type, and every change of it goes through one module.

**What does not hold.** The limit of three parameters is broken in every build. It is a rule the model knows, was given, and still breaks when a function needs a transaction, a clock, an actor, and an input. Banned names come back in places: run 4 named its 19 HTTP handlers `handleSignUp`, `handleBook`, and so on, and the Node build has 12 locals named `result`. The clock or a random source is called directly, outside the module that owns it, in six of the seven builds, most often to draw a request id.

**Structure.** The request never mentions folders. Every build chose the same layout from the skill text: `server` for transport, `services` for the product rules, `repositories` for storage, `infrastructure` for configuration and the database, `migrations`, one folder per part of the product inside each, and from run 2 on a composition module, and a `tests` folder split by part of the product wherever tests exist. Across the seven builds, 7 of 261 imports between modules cross a line the build's own architecture document draws.

## Where it goes wrong

**The brief, not the code.** 36 fix rounds in 182 tasks. 33 came from the brief: a plan that could not work as written, a requirement that contradicted another, a question left open. 3 came from the coder building a requirement wrong. The cheap model built what it was told. What it was told was sometimes wrong.

**Facts from memory.** Three of the four builds in the last round stopped on their first task because the design named a tool fact the lead had not looked up: a library version that was never published, a toolchain pinned by a number where the installed one is named `stable`, and an install command that overwrote a shared binary.

**A design that contradicts itself.** Four more stops were the approved design asking for two things at once: migrations before any table existed, two rules for one field, a wait longer than the timeout around it, two answers to one request.

**A guess treated as a cause.** The one task that failed both fix rounds, in run 2, failed on a cause the coder had reported as "inferred, not proven". The lead rewrote the test on that guess. A read only investigator then found the real cause in five minutes.

**Shutdown on Windows.** The Rust and Node services handle SIGTERM and SIGINT and were never shown stopping on a real signal. Ctrl+Break ends both with no shutdown.

**Cost sits with the lead.** The coder wrote every line for a quarter of the money. The lead's reading, planning, and accepting is the rest.

## What I take from it

Fully automated development works today for a backend of this size, when the design is approved first and the work is cut into tasks small enough to brief completely. It took between 1 h 19 min and 2 h 51 min to get a working service I had not touched, for $13 to $23, in a structure and a style I would have asked for.

The slow part was never the coding. It was the test loop: writing tests with the code, then running a growing suite after every step. Taking tests out of the build gave back most of the time. Asking for behavior tests afterwards gave tests that check what matters, and they found real defects. They still cost as much time as the suite takes to run, multiplied by how often the model runs it. In Go that was a 49 second suite made into a 9 minute one by the race detector, run 34 times. That is the next thing to fix.

## The same requests, built by Codex

I gave the same two products to OpenAI's Codex, with no test in any of the builds. The requests are word for word the ones Claude Code got, and my answers on room booking hold the same decisions, partly reworded. The runs differ in which model leads and which one codes.

| | [`codex-go-run-1`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/codex-go-run-1) | [`codex-go-run-2`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/codex-go-run-2) | [`codex-rust`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/codex-rust) | [`codex-python`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/codex-python) | [`codex-node`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/codex-node) |
| --- | --- | --- | --- | --- | --- |
| Product | Room booking | Room booking | Support tickets | Support tickets | Support tickets |
| Lead | gpt-6.3-astra | gpt-6.3-astra | gpt-6.2-sol | gpt-6.2-sol | gpt-6.2-sol |
| Coder | gpt-6.3-astra | gpt-6.2-sol | gpt-6-luna | gpt-6-luna | gpt-6-luna |
| Time | 29 min | 281 min, most of it server overload | 114 min | 82 min | 71 min |
| Cost | $8.56 | $8.45 | $2.26 | $0.98 | $0.79 |
| Code | 2,538 lines | 3,469 lines | 4,010 lines | 1,224 lines | 1,514 lines |
| Longest file | 146 lines | 209 lines | 781 lines | 441 lines | 357 lines |
| My checks through the API after the build | 114 of 119 | 115 of 119 | 76 of 76 | 75 of 76 | 76 of 76 |

Beside the Claude Code builds with no test:

| | Claude Code | Codex |
| --- | --- | --- |
| Room booking, Go | $13.05 and $23.27, 79 and 171 min | $8.56 and $8.45, 29 and 281 min |
| Support tickets, Rust | $18.91, 150 min, 75 of 77 | $2.26, 114 min, 76 of 76 |
| Support tickets, Python | $12.96, 97 min, 72 of 73 | $0.98, 82 min, 75 of 76 |
| Support tickets, Node | $15.65, 123 min, 75 of 76 | $0.79, 71 min, 76 of 76 |

1. **It is far cheaper on the small product.** The three ticket services cost $4.04 together, against $47.52 for the Claude Code builds. They pass nearly all of my checks too.
2. **A cheaper coder did not make the Go build cheaper.** It used more tokens, and the lead spent more on it.
3. **The code is less even.** Two of the five builds have a file longer than any Claude Code wrote, and the Python and Node projects carry no lint or format setup.
4. **OpenAI's servers were overloaded for four hours.** From 18:53 to 23:02 JST on 2026-12-12, requests to gpt-6.2-sol were turned away 33 times, and the retries scheduled 177 minutes of waiting in `codex-go-run-2`. In the same window gpt-6.3-astra had none. The times are on that [branch](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/codex-go-run-2).

Read this with care. Codex reports tokens, not money, so I priced the tokens of every request at OpenAI's published API rates; the Claude Code cost is the one it reports itself. The Codex builds ran one after another, and the Claude Code ticket builds shared it. The instructions to the two tools are not the same, and each build has its own design, so a check list was adapted to each one. Each number is one run.

## What this does not show

1. One run each. No repeat, so no measure of chance.
2. Two products, both small backends with SQLite. Nothing here is a frontend, a large codebase, or a change to existing code.
3. The rules changed between runs, so a difference between two runs can come from the rules or from chance.
4. The last four builds shared one machine and one account, and were stopped once and resumed.
5. The Go runs and the other three languages built different products, so languages do not compare with Go.
6. My checks from outside are a script, not a proof. Each branch names what its script does not reach.

## The branches

| Branch | What it is |
| --- | --- |
| [`go-run-1`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/go-run-1) | Room booking in Go. Tests written first, with each task. |
| [`go-run-2`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/go-run-2) | The same, with behavior tests through the API written with each task. |
| [`go-run-3`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/go-run-3) | The same, with no test. |
| [`go-run-4`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/go-run-4) | The same, with no test during the build, then behavior tests on request. |
| [`rust`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/rust) | Support tickets in Rust. No test during the build, then behavior tests on request. |
| [`python`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/python) | The same in Python. |
| [`node`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/node) | The same in TypeScript on Node. |
| [`codex-go-run-1`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/codex-go-run-1) | Room booking in Go, built by Codex with its top model in every role. No test. |
| [`codex-go-run-2`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/codex-go-run-2) | The same with a cheaper coder, through four hours of server overload. |
| [`codex-rust`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/codex-rust) | Support tickets in Rust, built by Codex with cheaper models. No test. |
| [`codex-python`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/codex-python) | The same in Python. |
| [`codex-node`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/codex-node) | The same in TypeScript on Node. |

On each Claude Code branch, `ARCHITECTURE.md` and `backlog/` are the lead's own working documents, as they stood when the run ended: the design I approved, every epic, story, and task, and beside each task the brief the coder built from (`*.brief.md`). My rules keep them out of the model's commits, so I added them afterwards, unchanged.

On each branch, `benchmark/transcript/` holds the session as recorded: a readable Markdown export of the lead and of each subagent, and the full records as gzip compressed JSON lines, thinking and system prompts included. One change was made to the records: an email address is replaced by `user@example.com`. On the Codex branches the text Codex stores encrypted and my account ids are left out as well.
