# Brief: E02/S01/T01 Sign up

Read this whole file. `ARCHITECTURE.md` is the approved architecture document; its Defaults section holds the product rules quoted here.

## Must

1. `migrations/0001_users.up.sql` creates `users` (`id INTEGER PRIMARY KEY`, `email TEXT NOT NULL UNIQUE`, `password_hash TEXT NOT NULL`, `role TEXT NOT NULL` checked to `customer` or `agent`, `created_at TEXT NOT NULL`), and `0001_users.down.sql` drops it. A fresh database and the database E01 left at `user_version` 0 both reach `user_version` 1 at startup.
2. `POST /accounts {"email": "Ana@Example.com", "password": "<12 or more characters>"}` answers 201 with exactly `id`, `email` `ana@example.com`, `role` `customer`, and `created_at` as RFC 3339 UTC ending in `Z`. The stored `password_hash` is an scrypt string (n 2^15, r 8, p 1, 16 byte random salt, 64 byte key, self describing), never the password; two sign ups with the same password store different hashes.
3. The same email again, in any letter case, answers 409 `email_taken`. Two sign ups for one new email sent at once give one 201 and one 409.
4. Each of these answers 400 `request_invalid` with one `errors` entry naming the field (`body.email` or `body.password`, the same form the E01 validation errors use): an email email-validator refuses (checked without DNS), a password of 11 characters, a password of 129 characters, a missing field, a field that is not a string. A body that is not JSON answers 400 `request_invalid` as E01 does. The password length counts characters, not bytes.
5. Password hashing never blocks other requests: while hashes run, a request to an unknown route is answered at once. At most 4 hashes run at the same moment; a request that cannot start its hash within 10 seconds answers 503 `server_busy`. Show the bound and the 503 through a scratch entry.
6. A SQLite busy or I/O failure while writing the user answers 503 `storage_unavailable`; any other SQLite error answers 500 `internal_error` and is logged.
7. A stored row whose `role` is neither `customer` nor `agent` is never read as either: it raises, and the request answers 500.
8. No password, password hash, or request body is logged.
9. `ruff check .` and `mypy --strict ticketdesk` pass. The work is one signed commit on `main`; nothing is pushed. Scratch files in `scratch/` are deleted before the commit.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. You do no work beyond this brief.

Quoted from the user: "Never run a docker command here. Git: init on main, signed commits, no push."

No test is written; each Must is shown by a run of the built program.

### Change map

- **Responsibility**: `services/accounts/` gains the account types, the email and password rules, the sign up use case, its errors, and its ports. `repositories/accounts/` gains the user store. `infrastructure/passwords/` gains the scrypt hasher and its concurrency bound. `server/rest/accounts/` gains the sign up route, its request and response shapes, and the mapping from accounts errors to problem categories. `composition.py` wires them.
- **Dependency**: rest -> accounts; accounts store -> accounts, database; passwords -> accounts; accounts -> clock; composition -> all of these. accounts imports no other project module but `pkg/clock`. rest never imports repositories, infrastructure, or sqlite3.
- **Boundary**: JSON body to `EmailAddress` and `Password` in rest, by calling the accounts parsers; `User` to JSON in rest; `NewUser` to a row and a row to `User` in the accounts store, which also turns sqlite3 errors into accounts errors; `Password` to `PasswordHash` in passwords.
- **Seam**: `POST /accounts` on the process started by `python -m ticketdesk`.
- **Reuse**: `ticketdesk/composition.py` `build_app`, `StartupError`; `ticketdesk/infrastructure/database/database.py` `Database.connect`; `ticketdesk/server/rest/app.py` `create_rest_app`, `answer_with_problem`; `ticketdesk/server/rest/problem.py` `problem_response`, `ProblemFieldError`, `RequestInvalidError`, `EmailTakenError`, `ServerBusyError`, `StorageUnavailableError`; `ticketdesk/server/rest/request_context.py` `request_id_of`; `ticketdesk/pkg/clock/clock.py` `Clock`. Libraries: `email_validator.validate_email` with deliverability checks off; `hashlib.scrypt`; `secrets.token_bytes`; `hmac.compare_digest` is for T02; `threading.BoundedSemaphore` with an acquire timeout; FastAPI `APIRouter` and exception handlers.

### Function plan

Top function, the route in `server/rest/accounts/routes.py`, a plain `def` so FastAPI runs it off the event loop:

```python
def sign_up(body: SignUpRequest) -> AccountResponse:
    email = parse_email(body.email)
    password = parse_password(body.password)
    user = accounts.sign_up(email, password)
    return account_response(user)
```

`accounts` reaches the route through `accounts_router(accounts: AccountService) -> APIRouter`. Status 201.

In the order to fill them:

- `services/accounts/errors.py`: `AccountsError(Exception)` base. `InvalidEmail(detail)`, `InvalidPassword(code, detail)` with codes `password_too_short`, `password_too_long`, `EmailTaken`, `PasswordHashingBusy`, `AccountsStorageUnavailable`.
- `services/accounts/accounts.py` (types and rules): `UserId = NewType("UserId", int)`; `Role` enum `customer`, `agent`; `EmailAddress` and `Password` value types (`Password` never shows its value in a repr or str); `PasswordHash = NewType("PasswordHash", str)`; frozen `NewUser(email, password_hash, role, created_at)` and `User(id, email, role, created_at)`. `MIN_PASSWORD_LENGTH = 12`, `MAX_PASSWORD_LENGTH = 128`. `parse_email(raw: str) -> EmailAddress` lowercases the normalized address, raises `InvalidEmail`. `parse_password(raw: str) -> Password` raises `InvalidPassword`.
- `services/accounts/ports.py`: `UserStore` Protocol with `add_user(new_user: NewUser) -> User`, raising `EmailTaken` or `AccountsStorageUnavailable`. `PasswordHasher` Protocol with `hash(password: Password) -> PasswordHash`, raising `PasswordHashingBusy`.
- `services/accounts/service.py`: `AccountService(users: UserStore, hasher: PasswordHasher, clock: Clock)`; `sign_up(email: EmailAddress, password: Password) -> User` hashes, then adds a `NewUser` with role `customer` and `created_at` from the clock.
- `infrastructure/passwords/scrypt.py`: `ScryptPasswordHasher` implementing `hash`. `MAX_CONCURRENT_HASHES = 4`, `HASH_WAIT_SECONDS = 10`; a hash that cannot acquire raises `PasswordHashingBusy`. The scrypt parameters are named constants.
- `repositories/accounts/users.py`: `SqliteUserStore(database: Database)` implementing `add_user`. A unique violation on `email` raises `EmailTaken`; a sqlite3 error whose primary result code is `SQLITE_BUSY`, `SQLITE_LOCKED`, or `SQLITE_IOERR` raises `AccountsStorageUnavailable`, chained; any other sqlite3 error, `no such table` included, propagates. That classification is written once, as `is_storage_unavailable(error: sqlite3.Error) -> bool` in `infrastructure/database/`, so every store calls it. `user_from_row(row) -> User` decodes and checks every column, raising on an unknown role. The column format of `created_at` is RFC 3339 UTC text, converted only here.
- `server/rest/accounts/routes.py`: `SignUpRequest(email: str, password: str)` with strict string fields, `AccountResponse(id, email, role, created_at)`, `account_response(user: User) -> AccountResponse`.
- `server/rest/accounts/problems.py`: `accounts_problem(error: AccountsError) -> ProblemError` mapping `InvalidEmail` to `RequestInvalidError` with a `body.email` field error, `InvalidPassword` to `RequestInvalidError` with a `body.password` field error carrying its code, `EmailTaken` to `EmailTakenError`, `PasswordHashingBusy` to `ServerBusyError`, `AccountsStorageUnavailable` to `StorageUnavailableError`. An `AccountsError` with no mapping raises, so it reaches the 500 path.
- `server/rest/app.py`: `create_rest_app(accounts: AccountService) -> FastAPI` includes `accounts_router(accounts)` and registers an `AccountsError` handler that answers `problem_response(accounts_problem(error), request_id)`.
- `composition.py`: `build_app` builds `SqliteUserStore(database)`, `ScryptPasswordHasher()`, `AccountService(users, hasher, clock)`, and passes the service to `create_rest_app`.

## Report

For each Must by number: what you ran and what came back, trimmed to what shows the result. Name the function that handles each of Musts 3, 5, 6, 7. Report `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output.
