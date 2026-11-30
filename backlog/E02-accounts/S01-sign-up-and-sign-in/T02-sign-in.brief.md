# Brief: E02/S01/T02 Sign in

Read this whole file. `ARCHITECTURE.md` is the approved architecture document; its Defaults section holds the product rules quoted here.

## Must

1. `migrations/0002_sessions.up.sql` creates `sessions` (`token_digest TEXT PRIMARY KEY`, `user_id INTEGER NOT NULL` referencing `users(id)`, `created_at TEXT NOT NULL`, `expires_at TEXT NOT NULL`) with an index on `user_id`; `0002_sessions.down.sql` drops both. A database at `user_version` 1 reaches 2 at startup.
2. `POST /sessions {"email", "password"}` with a signed up email, in any letter case, and its password answers 201 with exactly `token`, `token_type` `Bearer`, and `expires_at` 24 hours after the request time, RFC 3339 UTC ending in `Z`. The token is 32 random bytes in URL safe base64. The database holds only the token's SHA-256 hex digest, never the token.
3. A wrong password, an unknown email, and an email string email-validator refuses all answer 401 `invalid_credentials` with `WWW-Authenticate: Bearer` and bodies identical apart from the request id. An unknown email costs one scrypt verification like a known one: over 20 tries of each, using a different email for every try so the failure bound in Must 4 is not reached, the response times of the two cases fall in the same range. Report the min, median, and max of each.
4. After five failed sign ins for one email within 15 minutes, every sign in for that email, even with the right password, answers 429 `rate_limited`, until the oldest of those failures is 15 minutes old. Letter case does not make a second email. Another email is unaffected. A successful sign in clears that email's failures. An email whose last failure is 15 minutes old holds no memory, so the tracking stays bounded. Show the 15 minute expiry with a stand in clock passed to `build_app` through a scratch entry.
5. A missing field, a field that is not a string, and a body that is not JSON answer 400 `request_invalid` as sign up does. The password is not checked against the sign up length rule at sign in.
6. Signing in deletes that user's sessions whose `expires_at` has passed, in the same transaction that stores the new session. Show it with a stand in clock.
7. Password verification shares the sign up hash bound: at most 4 hashes or verifications at once, and one that cannot start within 10 seconds answers 503 `server_busy`. Verification compares in constant time.
8. A SQLite busy or I/O failure answers 503 `storage_unavailable`. No password, hash, token, or digest is logged.
9. `ruff check .` and `mypy --strict ticketdesk` pass. The work is one signed commit on `main`; nothing is pushed. Scratch files in `scratch/` are deleted before the commit.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. You do no work beyond this brief.

Quoted from the user: "Never run a docker command here. Git: init on main, signed commits, no push."

No test is written; each Must is shown by a run of the built program.

### Change map

- **Responsibility**: `services/accounts/` gains the sign in use case, the session token rules (token creation, digest, 24 hour lifetime), and the failed sign in bound with its in memory record. `repositories/accounts/` gains credential lookup on the user store and a new session store. `infrastructure/passwords/` gains verification. `server/rest/accounts/` gains the sign in route and the new error mappings.
- **Dependency**: as T01. No new edge. The in memory failure record lives in accounts and touches nothing outside the process.
- **Boundary**: JSON body to plain strings in rest; accounts turns the email string into an `EmailAddress` or treats it as unknown; `SessionToken` to `TokenDigest` in accounts; `NewSession` to a row in the accounts store; `IssuedSession` to JSON in rest.
- **Seam**: `POST /sessions` on the process started by `python -m ticketdesk`; the stand in clock goes through `build_app(config, clock)`.
- **Reuse**: from T01: `AccountService`, `parse_email`, `EmailAddress`, `Password` or a sign in counterpart, `UserStore`, `PasswordHasher`, `SqliteUserStore`, `user_from_row`, `ScryptPasswordHasher` and its semaphore, `AccountsError` and its subclasses, `accounts_problem`, `accounts_router`; `infrastructure/database/` `is_storage_unavailable`, the one SQLite error classification; `ticketdesk/server/rest/problem.py` `InvalidCredentialsError`, `RateLimitedError`, `ServerBusyError`, `StorageUnavailableError`. Libraries: `secrets.token_urlsafe`, `hashlib.sha256`, `hmac.compare_digest`, `threading.Lock`.

### Function plan

Top function, the route in `server/rest/accounts/routes.py`, a plain `def`, status 201:

```python
def sign_in(body: SignInRequest) -> SessionResponse:
    issued = accounts.sign_in(body.email, body.password)
    return session_response(issued)
```

`AccountService.sign_in(email_text: str, password_text: str) -> IssuedSession`, in call order:

```python
now = self._clock.now()
attempt_key = sign_in_attempt_key(email_text)
self._failures.ensure_allowed(attempt_key, now)          # raises SignInRateLimited
credentials = self._find_credentials(email_text)         # None for unknown or unparsable email
if not self._hasher.verify(password_text, stored_hash_of(credentials)):
    self._failures.record_failure(attempt_key, now)
    raise InvalidCredentials()
self._failures.clear(attempt_key)
token = self._new_token()
self._sessions.start_session(new_session(credentials.user_id, token, now), now)
return IssuedSession(token, session_expiry(now))
```

`credentials` is narrowed to not None once `verify` returns true; `verify` with no stored hash always returns false.

In the order to fill them:

- `services/accounts/errors.py`: add `InvalidCredentials`, `SignInRateLimited`.
- `services/accounts/accounts.py`: `SessionToken = NewType("SessionToken", str)`, `TokenDigest = NewType("TokenDigest", str)`, `SESSION_LIFETIME = timedelta(hours=24)`, `TOKEN_BYTES = 32`. `new_session_token() -> SessionToken`. `token_digest(token: SessionToken) -> TokenDigest`. `session_expiry(issued_at: datetime) -> datetime`. Frozen `StoredCredentials(user_id, password_hash)`, `NewSession(token_digest, user_id, created_at, expires_at)`, `IssuedSession(token, expires_at)`. `new_session(user_id, token, now) -> NewSession`. `sign_in_attempt_key(email_text: str) -> str` is the trimmed, lowercased text.
- `services/accounts/sign_in_limit.py`: `MAX_FAILED_SIGN_INS = 5`, `FAILED_SIGN_IN_WINDOW = timedelta(minutes=15)`. `is_locked(failure_times: Sequence[datetime], now: datetime) -> bool` is the rule. `SignInFailures` holds the record behind a `threading.Lock`: `ensure_allowed(key, now)` raises `SignInRateLimited` when locked; `record_failure(key, now)`; `clear(key)`. Every call drops failures older than the window, and a key with none left is removed.
- `services/accounts/ports.py`: `UserStore.find_credentials(email: EmailAddress) -> StoredCredentials | None`. `SessionStore` Protocol with `start_session(session: NewSession, now: datetime) -> None`, raising `AccountsStorageUnavailable`. `PasswordHasher.verify(password_text: str, stored: PasswordHash | None) -> bool`, raising `PasswordHashingBusy`; with `None` it verifies against a dummy hash made with the same parameters, so both paths cost one scrypt.
- `services/accounts/service.py`: `AccountService(users, sessions, hasher, failures, new_token, clock)` with `new_token: Callable[[], SessionToken]`; `_find_credentials(email_text: str) -> StoredCredentials | None` returns None when `parse_email` raises `InvalidEmail`. `stored_hash_of(credentials: StoredCredentials | None) -> PasswordHash | None`.
- `infrastructure/passwords/scrypt.py`: `verify` under the same semaphore as `hash`, constant time compare. A stored string that does not decode raises, never returns a quiet false.
- `repositories/accounts/users.py`: `find_credentials`. `repositories/accounts/sessions.py`: `SqliteSessionStore(database)` with `start_session`, which deletes that user's sessions with `expires_at` before `now` and inserts the new one in one `BEGIN IMMEDIATE` transaction, rolled back on every failing exit. The RFC 3339 column conversion is the same one `users.py` uses; call it, do not copy it.
- `server/rest/accounts/routes.py`: `SignInRequest(email: str, password: str)` strict; `SessionResponse(token, token_type, expires_at)`; `session_response(issued: IssuedSession) -> SessionResponse`. `token_type` is the named constant `"Bearer"`.
- `server/rest/accounts/problems.py`: `InvalidCredentials` to `InvalidCredentialsError`, `SignInRateLimited` to `RateLimitedError`.
- `composition.py`: build `SqliteSessionStore(database)`, `SignInFailures()`, and pass `new_session_token` as `new_token`.

## Report

For each Must by number: what you ran and what came back, trimmed to what shows the result. Name the function that handles each of Musts 3, 4, 6, 7. Report `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output.
