# Go with Codex, run 2: a room booking backend, a cheaper coder, and four hours of server overload

Written end to end by OpenAI's Codex. Every commit below the ones marked `docs(benchmark)` is the model's own, in the order it made them. Nobody edited or reviewed the code.

This is one branch of a benchmark. The summary across all runs is on [`main`](https://github.com/MeGaNeKoS/claude-code-build-benchmark). The guides the model wrote, where it wrote any, are in the root folder, unchanged.

## How the run was made

| | |
| --- | --- |
| Tool | Codex 0.177.1, headless, one session |
| Lead | gpt-6.3-astra, medium effort. It designs the system, briefs the coder, and accepts the work. |
| Coder | gpt-6.2-sol, medium effort. Three subagents: planning files, backend, guides |
| What I gave it | One request with instructions on which model codes, one set of answers, and one approval of the design and the backlog |
| Tests | None, by my rule: each requirement is shown in a run of the built program |
| Date | 2026-12-12, 18:29 to 23:11 JST |

Rooms with a capacity and opening hours, bookings by one hour slot, a day view, cancel and reschedule, a waitlist with automatic promotion, a CSV export for admins, SQLite. The request is word for word the one Claude Code got, and my answers hold the same decisions. The full request is in [`lead.md`](../benchmark/transcript/lead.md).

## Result

| | |
| --- | --- |
| Time | 281 min |
| Cost at API prices | $8.45 ($4.28 lead, $4.17 coders) |
| Tasks | 9 |
| Commits, all signed | 11 |
| Lines of code, blank and comment lines left out | 3,469 in 53 files |
| Longest file | 209 lines |
| Fix rounds | 3 in the build, 1 in the planning files |
| My checks through the API after the build | 115 of 119 |

The build, `go vet`, `gofmt`, and the lint all pass. The check list was written for [`go-run-4`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/go-run-4), and its driver was adapted to this build's routes and field names. The four checks that fail:

| Check | What the build does |
| --- | --- |
| A room name in other letter case is refused | It is accepted as a new room |
| The room list holds three rooms | It holds four, a consequence of the one above |
| A waitlist entry says it is waiting | The entry has no status field |
| An export over more than 366 days is refused | It is answered |

The coder is four times cheaper per token than the one in [`codex-go-run-1`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/codex-go-run-1), and the bill came out the same: it used more tokens, and the lead spent $1.61 more.

## The server overload

The time of this run is mostly not the model working. OpenAI's servers answered requests to gpt-6.2-sol with `server_overloaded`, and Codex waited five to six minutes before nearly every retry.

| | |
| --- | --- |
| First overload answer | 2026-12-12 18:53:14 JST |
| Last overload answer | 2026-12-12 23:02:17 JST |
| Overload answers | 33, all of them on gpt-6.2-sol |
| Waiting scheduled by the retries | 177 min |
| Longest streaks | Five retries in a row, twice: from 21:26 and from 22:21 JST |
| gpt-6.2-sol requests answered in the same window | 111 |
| gpt-6.3-astra requests answered in the same window | 68, with no overload answer |

So it was not down. It let some requests through and turned others away for just over four hours. gpt-6.2-sol led the next three builds, from 23:11 to 03:39 JST, with no overload answer. gpt-6-luna was not in use during the window, so this says nothing about it.

The lead interrupted a subagent twice in the last task after it stalled. The time of this run does not compare with any other run here. The cost and the checks do.

## Where the cost comes from

Codex reports tokens, not money. I counted the tokens of every request in the session records, each request once, and priced them at OpenAI's published API rates, read on 2026-12-27.

| Session | Model | Uncached input | Cached input | Output | Cost |
| --- | --- | --- | --- | --- | --- |
| Lead | astra | 104,934 | 7,338,624 | 12,590 | $4.28 |
| Planning files | sol | 114,250 | 1,227,520 | 11,964 | $0.47 |
| Backend coder | sol | 491,549 | 14,669,696 | 98,791 | $3.44 |
| Guides | sol | 59,209 | 521,216 | 9,092 | $0.26 |

| Per million tokens | Uncached input | Cached input | Output |
| --- | --- | --- | --- |
| gpt-6.3-astra | $8.00 | $0.40 | $40.00 |
| gpt-6.2-sol | $2.00 | $0.10 | $10.00 |
| gpt-6-luna | $0.10 | $0.01 | $0.50 |

No request was long enough for the higher long context price. The runs themselves were on a subscription, so this is what the tokens would cost through the API, not what I paid.

## The plan it worked from

`ARCHITECTURE.md` and `BACKLOG.md` in the root folder are the design and backlog I approved, as they stand at the model's last commit.

## Transcript

`benchmark/transcript/` holds the session as recorded: the lead and each subagent as readable Markdown, and the full records in `raw/` as gzip compressed JSON lines.

Codex stores the messages between the lead and its subagents, and the model's reasoning, encrypted. So the briefs cannot be read here, unlike on the Claude Code branches. Three changes were made to the records: the encrypted text is replaced by a note, my OpenAI account ids are removed, and email addresses at gmail.com are replaced by `user@example.com`.
