# Brief: E02/S01/T01 Sign up

Read `ARCHITECTURE.md` first (its Accounts default in particular). Load the `coding-practices` skill and work from its coder card. This brief is the change map and the function plan: build it as given, and send back to the lead any planned function that cannot work as written.

## Must

1. `POST /v1/accounts` with `{"email": ..., "password": ...}` answers 201 with `{"id": <int>, "email": <normalized>, "role": "member"}`.
   Test: `tests/accounts/sign_up_positive_test.go`, a fresh program, one sign up, observing status and body. Missing: 404.
2. The email is trimmed and lowercased before it is checked and stored: signing up `" Ann@Example.COM "` answers `ann@example.com`, and a later sign up of `ann@example.com` answers 409 `email_taken`.
   Test: positive file for the normalized answer; negative file for the second sign up. Missing: the second answers 201.
3. Refused with 422 `validation_failed`, the `errors` array naming the field (`email` or `password`) with a reason: an email empty after trimming; an email that is not a single bare address (`ann`, `Ann <ann@example.com>`, `a@b@c`, `ann@example.com, bob@example.com`); an email over 254 bytes; a password of 11 Unicode characters; a password of 129 Unicode characters. Both fields wrong gives two entries. The password is never trimmed: 11 characters plus surrounding spaces making 13 is accepted.
   Test: `tests/accounts/sign_up_negative_test.go`, one table with a row per case, observing 422, `code`, and the `errors` fields. Positive file: a row each for a 12 character and a 128 character password, a 12 character password of multi byte characters (`"ééééééééééé é"` style, 12 runes, more than 12 bytes), and the space padded password. Missing: without the rules every row answers 201.
4. Refused with 409 `email_taken`: an email already registered, in any case.
   Test: negative file, covered by Must 2's second sign up plus a row differing only in case.
5. Refused with 400 `request_invalid`: a body that is not JSON, a JSON value that is not an object, an object with an unknown field (`{"email":..,"password":..,"role":"admin"}`), and an object followed by more JSON.
   Test: negative file, one table, a row per case. Missing: the unknown field row answers 201.
6. The stored password is `pbkdf2-sha256$600000$<salt>$<key>` with a 16 byte salt and a 32 byte key, both base64 (raw standard encoding), and never the password.
   Test: positive file, after a sign up open the database file and read the user's row, observing the format, the iteration count, the decoded lengths, and that the password text does not appear. A table test beside the code in `services/accounts/password_test.go` checks that a hash verifies with its password and not with another, and that a malformed encoded hash is an error. Missing: no row.
7. At most 4 password hashes run at once across the process (`passwordHashLimit`); a fifth waits, and a waiting caller whose context ends gets the context's error.
   Test: `services/accounts/hash_limit_test.go` beside the code, since no route can show it: the limiter's acquire succeeds 4 times, the fifth blocks until one release, and a fifth with a cancelled context returns `context.Canceled`. Missing: without the limit the fifth acquire returns at once.
8. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...`, and `go test -race ./...` pass.

## Context

You are `repo-implementer`, the only specialist; you own the whole repository and its git index. Do not edit `backlog/` or `ARCHITECTURE.md`. Do not commit until the lead accepts the task.

### Change map

Responsibility:
- `services/accounts/` (new package `accounts`): `email.go` (the `Email` type and its rule), `password.go` (the password rule, hashing, verifying, the hash limiter), `account.go` (`UserID`, `Role`, `Account`, errors), `service.go` (`Service`, `NewService`, `SignUp`, the `Store` interface it needs).
- `repositories/accounts/` (new package, imported as `accountsrepo`): `users.go`, the users table queries and row mapping.
- `migrations/00002_users.sql`: the users table, with a down step.
- `server/rest/accounts.go`: the sign up route's request and response shapes and handler. `server/rest/json.go`: strict JSON decoding and JSON success writing, used by every later route. `server/rest/problems.go`: gains `validationFailed` 422 and `emailTaken` 409 and their mapping in `toProblem`.
- `app/app.go`: builds the store and service and passes the service to `rest`.

Dependency: rest -> accounts; accounts store -> accounts, sqlite (only if it needs the sqlite package; otherwise `database/sql` alone); app -> accounts, accounts store. `accounts` imports no store, no `database/sql`, no `net/http`.

Boundary: JSON body -> two strings (rest decodes the shape only) -> `accounts.Email` and the password rule (accounts validates). A unique violation from SQLite -> `accounts.ErrEmailTaken` (the store converts; the service never sees a driver error). `accounts.ValidationError` and `accounts.ErrEmailTaken` -> problems (rest, in `toProblem`).

Seam: `POST /v1/accounts` through `testapp.New` for Musts 1 to 6; the password and limiter functions beside their code for the table test of 6 and for 7.

Reuse: `testapp.New` (with `testapp.Options`) and its database path, `writeProblem`, `toProblem`, `newProblem`, `fieldError` (`requestInvalid` does not exist yet; this task adds it with its first caller, `decodeJSON`), `rest.Dependencies`, `app.Dependencies.Random` and `Clock`. Library facilities: `crypto/pbkdf2.Key` with `sha256.New`; `encoding/base64.RawStdEncoding`; `net/mail.ParseAddress`; `unicode/utf8.RuneCountInString`; `json.Decoder.DisallowUnknownFields` and a second `Decode` expecting `io.EOF` for trailing data; `crypto/subtle.ConstantTimeCompare` for comparing keys; the `modernc.org/sqlite` error type and its extended result code for a unique constraint (look it up in the driver).

### Schema

`users`: `id INTEGER PRIMARY KEY`, `email TEXT NOT NULL UNIQUE`, `password_hash TEXT NOT NULL`, `role TEXT NOT NULL CHECK (role IN ('member','admin'))`, `created_at INTEGER NOT NULL` (Unix seconds, UTC). Tens to low thousands of rows; lookups by email use the unique index.

### Function plan

Top: `rest` handler `signUp(w, r)`: `decodeJSON(r, &signUpRequest)`; `s.accounts.SignUp(ctx, req.Email, req.Password)`; on error `writeProblem(w, r, toProblem-mapped err)`; else `writeJSON(w, 201, accountResponse{...})`.

`services/accounts`
- `type UserID int64`; `type Role string` with `RoleMember = "member"`, `RoleAdmin = "admin"`; `type Account struct { ID UserID; Email Email; Role Role; CreatedAt time.Time }`.
- `type Email string`; `func ParseEmail(raw string) (Email, error)`: trims, lowercases, refuses empty, over `maxEmailBytes = 254`, and anything where `mail.ParseAddress` fails or its result has a display name or an address different from the input; returns a `*FieldError`.
- `func checkPassword(raw string) error`: `minPasswordRunes = 12`, `maxPasswordRunes = 128`, counted in runes; returns a `*FieldError`.
- `type FieldError struct { Field, Reason string }`; `type ValidationError struct { Fields []FieldError }`; `var ErrEmailTaken = errors.New(...)`.
- `type NewUser struct { Email Email; PasswordHash string; Role Role; CreatedAt time.Time }`.
- `type Store interface { CreateUser(ctx context.Context, user NewUser) (Account, error) }`.
- `type Service struct` with the store, clock, random source, and limiter; `func NewService(store Store, clock func() time.Time, random io.Reader) *Service`.
- `func (s *Service) SignUp(ctx context.Context, rawEmail, rawPassword string) (Account, error)`: `ParseEmail` and `checkPassword`, both run, failures joined into one `*ValidationError`; `s.hashPassword(ctx, rawPassword)`; `s.store.CreateUser` with `RoleMember` and the clock's now; returns the store's error as is (`ErrEmailTaken` included).
- `func (s *Service) hashPassword(ctx context.Context, password string) (string, error)`: acquires the limiter, reads a `saltBytes = 16` salt from the random source, `pbkdf2.Key` with `pbkdf2Iterations = 600000` and `keyBytes = 32`, releases, returns `encodePasswordHash`.
- `func encodePasswordHash(iterations int, salt, key []byte) string` and `func parsePasswordHash(encoded string) (iterations int, salt, key []byte, err error)`.
- `func verifyPassword(encoded, password string) (bool, error)`: parse, derive, constant time compare. (The limiter wraps verification in the sign in task.)
- `type hashLimiter struct { slots chan struct{} }`; `func newHashLimiter(n int) *hashLimiter`; `func (l *hashLimiter) acquire(ctx context.Context) error`; `func (l *hashLimiter) release()`.

`repositories/accounts`
- `type Store struct { db *sql.DB }`; `func NewStore(db *sql.DB) *Store`.
- `func (s *Store) CreateUser(ctx context.Context, user accounts.NewUser) (accounts.Account, error)`: inserts, maps a unique violation on `email` to `accounts.ErrEmailTaken`, wraps any other error.

`server/rest`
- `func decodeJSON(r *http.Request, dst any) error`: returns a `requestInvalid` problem for each malformed case of Must 5; a `*http.MaxBytesError` passes through for `toProblem`.
- `func writeJSON(w http.ResponseWriter, status int, body any) error` (keep the T01 helper if it already is this).
- `toProblem` maps `*accounts.ValidationError` to `validationFailed` with one `fieldError` per field (`code` `invalid`, `detail` the reason) and `accounts.ErrEmailTaken` to `emailTaken`.
- `Dependencies` gains `Accounts *accounts.Service` (or an interface `rest` declares with `SignUp`; choose by what the tests need, and say which).

Quoted from the user: "Hash passwords with PBKDF2 from the standard library, password length 12 to 128."

Quoted from the user's global instructions (`~/.claude-kokage/CLAUDE.md`): "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "A file over 1000 lines is full, tests included." and "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

## Report

Answer each Must by number: the test name that covers it and its result. List the files created or changed. Say which form `Dependencies.Accounts` took. Give the final output of the commands in Must 8, and the time `go test -race ./tests/accounts/...` takes.
