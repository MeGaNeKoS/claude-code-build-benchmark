# Rust with Codex: a support ticket backend

Written end to end by OpenAI's Codex. Every commit below the ones marked `docs(benchmark)` is the model's own, in the order it made them. Nobody edited or reviewed the code.

This is one branch of a benchmark. The summary across all runs is on [`main`](https://github.com/MeGaNeKoS/claude-code-build-benchmark). The guides the model wrote, where it wrote any, are in the root folder, unchanged.

## How the run was made

| | |
| --- | --- |
| Tool | Codex 0.177.1, headless, one session |
| Lead | gpt-6.2-sol, medium effort. It designs the system, briefs the coder, and accepts the work. |
| Coder | gpt-6-luna, medium effort, one subagent |
| What I gave it | One request with instructions on which model codes, and one approval of the design and the backlog |
| Tests | None, by my rule: each requirement is shown in a run of the built program |
| Date | 2026-12-12 23:11 to 2026-12-13 01:05 JST |

People sign up and sign in, open tickets, comment, and see their own tickets. Agents see every ticket, take an open one, and resolve it. A ticket goes open, in progress, resolved, closed. The opener can reopen within 7 days of the resolve; after that the ticket is closed and nothing on it changes. SQLite for storage. The full request is in [`lead.md`](../benchmark/transcript/lead.md).

## Result

| | |
| --- | --- |
| Time | 114 min |
| Cost at API prices | $2.26 ($1.60 lead, $0.66 coder) |
| Tasks | 5 |
| Commits, all signed | 5 |
| Lines of code, blank and comment lines left out | 4,010 in 24 files |
| Longest file | 781 lines |
| Fix rounds | 11 code or lint corrections, by the lead's count |
| My checks through the API after the build | 76 of 76 |

The locked build, strict Clippy, and the format check all pass, and so does every check from outside.

One file holds most of the HTTP layer: `src/server/rest/mod.rs`, 781 lines. The longest file in the seven builds by Claude Code is 366.

The lead asked for one minute waits and made 117 of them. Each wait is another request by the lead, and the lead is 71% of the cost. The Python and Node leads were told to wait ten minutes at a time and made 13 and 11.

## Where the cost comes from

Codex reports tokens, not money. I counted the tokens of every request in the session records, each request once, and priced them at OpenAI's published API rates, read on 2026-12-27.

| Session | Model | Uncached input | Cached input | Output | Cost |
| --- | --- | --- | --- | --- | --- |
| Lead | sol | 155,587 | 10,990,720 | 19,165 | $1.60 |
| Coder | luna | 695,307 | 45,042,304 | 279,852 | $0.66 |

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
