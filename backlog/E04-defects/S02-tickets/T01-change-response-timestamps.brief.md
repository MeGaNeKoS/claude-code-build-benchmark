# Brief: E04/S02/T01 Status change responses disagree with the stored timestamps

Read this whole file and the ticket beside it.

## Must

1. The body of each `POST /tickets/{id}/take` and `POST /tickets/{id}/resolve` response equals the body of a `GET /tickets/{id}` made right after it, field for field, with the system clock (sub second times).
2. Every timestamp the API returns, on tickets, comments, accounts, and sessions, has whole seconds and ends in `Z`; shown on one response of each.
3. Every timestamp the tickets service stores or compares is the same whole second value it returns, so the 7 day window later computed from `resolved_at` uses the value the client saw.
4. Take and resolve otherwise behave as before: one take and one refused take, one resolve and one refused resolve.
5. `ruff check .` and `mypy --strict ticketdesk` pass. `ruff format` runs only on files this task changes. The work is one signed commit on `main`; nothing is pushed. Scratch files in `scratch/` are deleted before the commit.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. You do no work beyond this brief.

Quoted from the user: "Never run a docker command here. Git: init on main, signed commits, no push."

No test is written; each Must is shown by a run of the built program.

### Change map

- **Responsibility**: `pkg/clock/` owns time: `SystemClock.now()` returns the current UTC time with microseconds set to zero, so every service gets whole seconds from the one place time enters. No other module truncates.
- **Dependency**: no new edge.
- **Seam**: the ticket change routes and `GET /tickets/{id}` on the process started by `python -m ticketdesk`.
- **Reuse**: `ticketdesk/pkg/clock/clock.py` `SystemClock.now`.

## Report

For each Must by number: what you ran and what came back. Report `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output.
