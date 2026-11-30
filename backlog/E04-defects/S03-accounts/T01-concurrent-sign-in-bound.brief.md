# Brief: E04/S03/T01 Concurrent wrong sign ins pass the failure bound

Read this whole file and the ticket beside it.

## Must

1. `tests.accounts.test_sign_in_negative` `test_concurrent_wrong_passwords_are_bounded_at_five` passes, unchanged: of ten concurrent wrong sign ins for one email at most five answer 401 and the rest 429 `rate_limited`, and the right password then answers 429.
2. A sign in attempt holds a place in the bound while it runs. While the recent failures for the email plus the attempts still running for it reach five, a new attempt is refused with 429 `rate_limited` before any password is hashed.
3. Every attempt gives its place back exactly once on every exit: a wrong password turns it into a recorded failure; a success gives it back and clears the email's failures, as today; any other exit (an exception from hashing, such as `PasswordHashingBusy`, or from the store) gives it back with no failure recorded. An email with no failures and no running attempt holds no entry.
4. The existing behavior holds: five sequential failures then 429; 15 minutes after the first failure the right password signs in; four failures, a success, four failures, a success all answer as before. The whole suite passes in the foreground (`.venv/Scripts/python -m unittest discover -s tests -t .`), except `tests.accounts.test_bearer_token_negative` log noise, which is E04/S04/T01 and not this task.
5. `ruff check .` and `mypy --strict ticketdesk` pass. `ruff format` runs only on files this task changes. The work is one signed commit on `main`; nothing is pushed. No test is added or changed.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. You do no work beyond this brief.

Quoted from the user: "Never run a docker command here." and "Git: init on main, signed commits, no push." and "Builds, lint, and tests run in the foreground."

### Change map

- **Responsibility**: `ticketdesk/services/accounts/sign_in_limit.py` `SignInFailures` owns the bound, the running attempts included; `ticketdesk/services/accounts/service.py` `AccountService.sign_in` owns calling it around the credential check.
- **Dependency**: no new edge.
- **Seam**: `POST /sessions`.
- **Reuse**: `MAX_FAILED_SIGN_INS`, `FAILED_SIGN_IN_WINDOW`, `recent_failures`, `SignInRateLimited`, the existing `threading.Lock`.

### Function plan

`AccountService.sign_in(email_text, password_text) -> IssuedSession`, in order: take `now` from the clock and the attempt key; `failures.reserve_attempt(key, now)`; check the credentials (find and verify, as today); on a wrong password or unknown email, `failures.record_failure(key, now)` and raise `InvalidCredentials`; on a match, `failures.clear(key)` and start the session as today; if checking raises anything, `failures.release_attempt(key)` and let the error propagate. Each attempt ends in exactly one of `record_failure`, `clear`, `release_attempt`.

In `SignInFailures`, every method runs under the one lock:
- `reserve_attempt(key: str, now: datetime) -> None`: drops expired failures; raises `SignInRateLimited` when recent failures plus running attempts for the key are at least `MAX_FAILED_SIGN_INS`; else counts one more running attempt.
- `record_failure(key: str, now: datetime) -> None`: one running attempt fewer, one failure at `now` more.
- `clear(key: str) -> None`: one running attempt fewer, the key's failures removed.
- `release_attempt(key: str) -> None`: one running attempt fewer.
- `ensure_allowed` is replaced by `reserve_attempt`; nothing else calls it.

## Report

For each Must by number: what you ran and what came back. Give the full output of the unittest run, `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output.
