# Go with Codex, run 1: a room booking backend, the top model in every role

Written end to end by OpenAI's Codex. Every commit below the ones marked `docs(benchmark)` is the model's own, in the order it made them. Nobody edited or reviewed the code.

This is one branch of a benchmark. The summary across all runs is on [`main`](https://github.com/MeGaNeKoS/claude-code-build-benchmark). The guides the model wrote, where it wrote any, are in the root folder, unchanged.

## How the run was made

| | |
| --- | --- |
| Tool | Codex 0.177.1, headless, one session |
| Lead | gpt-6.3-astra, medium effort. It designs the system, briefs the coder, and accepts the work. |
| Coder | gpt-6.3-astra, medium effort. One subagent for setup, one for everything else |
| What I gave it | One request, one set of answers, and one approval of the design and the backlog |
| Tests | None, by my rule: each requirement is shown in a run of the built program |
| Date | 2026-12-12, 17:47 to 18:16 JST |

Rooms with a capacity and opening hours, bookings by one hour slot, a day view, cancel and reschedule, a waitlist with automatic promotion, a CSV export for admins, SQLite. The request is word for word the one Claude Code got, and my answers hold the same decisions. The full request is in [`lead.md`](../benchmark/transcript/lead.md).

## Result

| | |
| --- | --- |
| Time | 29 min |
| Cost at API prices | $8.56 ($2.66 lead, $5.89 coders) |
| Tasks | 13 |
| Commits, all signed | 14 |
| Lines of code, blank and comment lines left out | 2,538 in 47 files |
| Longest file | 146 lines |
| Fix rounds | Not reported by the lead |
| My checks through the API after the build | 114 of 119 |

The build, `go vet`, `gofmt`, and the lint all pass. The check list was written for [`go-run-4`](https://github.com/MeGaNeKoS/claude-code-build-benchmark/tree/go-run-4), and its driver was adapted to this build's routes and field names. The five checks that fail:

| Check | What the build does |
| --- | --- |
| Sign in answers with a token and its expiry | It answers with the token only |
| A room name in other letter case is refused | Names are case sensitive, as its own design says |
| The room list holds three rooms | It holds four, a consequence of the one above |
| A waitlist entry says it is waiting | The entry has no status field |
| A deleted room's name is free again | The name stays taken, as its own design says |

My request asks for none of the four behaviors behind these.

## Where the cost comes from

Codex reports tokens, not money. I counted the tokens of every request in the session records, each request once, and priced them at OpenAI's published API rates, read on 2026-12-27.

| Session | Model | Uncached input | Cached input | Output | Cost |
| --- | --- | --- | --- | --- | --- |
| Lead | astra | 57,216 | 4,022,528 | 14,925 | $2.66 |
| Setup coder | astra | 12,576 | 882,816 | 1,229 | $0.50 |
| Backend coder | astra | 49,344 | 8,980,992 | 35,115 | $5.39 |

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
