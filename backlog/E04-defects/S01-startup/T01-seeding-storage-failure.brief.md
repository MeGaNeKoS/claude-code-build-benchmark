# Brief: E04/S01/T01 Storage failure during agent seeding

Read this whole file and the ticket beside it.

## Must

1. With another connection holding `BEGIN IMMEDIATE` (or `BEGIN EXCLUSIVE`) on the database file through startup, `python -m ticketdesk` exits 1 with a stderr message saying the database is unavailable and naming `TICKETDESK_DATABASE_PATH`, and prints no traceback.
2. With the database free, startup behaves as before: the agent signs in (201).
3. `ruff check .` and `mypy --strict ticketdesk` pass. `ruff format` runs only on files this task changes. The work is one signed commit on `main`; nothing is pushed. Scratch files in `scratch/` are deleted before the commit.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. You do no work beyond this brief.

Quoted from the user: "Never run a docker command here. Git: init on main, signed commits, no push."

No test is written; each Must is shown by a run of the built program.

### Change map

- **Responsibility**: `composition.py` `seed_agent` turns `AccountsStorageUnavailable` into `StartupError`, as it already does for the config errors.
- **Dependency**: no new edge.
- **Seam**: process start, `python -m ticketdesk`.
- **Reuse**: `seed_agent`, `StartupError`, `AccountsStorageUnavailable`, `report_startup_error`.

## Report

For each Must by number: what you ran and what came back. Report `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output.
