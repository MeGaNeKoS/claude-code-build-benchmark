# Node with Codex: a support ticket backend for eighty cents

Written end to end by OpenAI's Codex. Every commit below the ones marked `docs(benchmark)` is the model's own, in the order it made them. Nobody edited or reviewed the code.

This is one branch of a benchmark. The summary across all runs is on [`main`](https://github.com/MeGaNeKoS/claude-code-build-benchmark). The guides the model wrote, where it wrote any, are in the root folder, unchanged.

## How the run was made

| | |
| --- | --- |
| Tool | Codex 0.177.1, headless, one session |
| Lead | gpt-6.2-sol, medium effort. It designs the system, briefs the coder, and accepts the work. |
| Coder | gpt-6-luna, low effort, one subagent |
| What I gave it | One request with instructions on which model codes and how long to wait, and one approval of the design and the backlog |
| Tests | None, by my rule: each requirement is shown in a run of the built program |
| Date | 2026-12-13, 02:28 to 03:39 JST |

People sign up and sign in, open tickets, comment, and see their own tickets. Agents see every ticket, take an open one, and resolve it. A ticket goes open, in progress, resolved, closed. The opener can reopen within 7 days of the resolve; after that the ticket is closed and nothing on it changes. SQLite for storage. The full request is in [`lead.md`](../benchmark/transcript/lead.md).

## Result

| | |
| --- | --- |
| Time | 71 min |
| Cost at API prices | $0.79 ($0.47 lead, $0.32 coder) |
| Tasks | 6, and one defect |
| Commits, all signed | 7 |
| Lines of code, blank and comment lines left out | 1,514 in 26 files |
| Longest file | 357 lines |
| Fix rounds | 6, one of them for the defect |
| My checks through the API after the build | 76 of 76 |

Every check from outside passes, before and after the lead fixed a defect it found itself in the readiness answer.

The project carries no lint or format script. Biome, run from outside, reports seven warnings and no error, and none of the 24 files it checked is formatted.

## Where the cost comes from

Codex reports tokens, not money. I counted the tokens of every request in the session records, each request once, and priced them at OpenAI's published API rates, read on 2026-12-27.

| Session | Model | Uncached input | Cached input | Output | Cost |
| --- | --- | --- | --- | --- | --- |
| Lead | sol | 55,757 | 2,189,952 | 13,989 | $0.47 |
| Coder | luna | 384,143 | 20,048,768 | 170,723 | $0.32 |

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
