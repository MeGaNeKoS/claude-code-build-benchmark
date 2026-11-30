# Brief: E02/S01/T02 Sign in and sign out

Read `ARCHITECTURE.md` first (its Accounts default in particular). Load the `coding-practices` skill and work from its coder card. This brief is the change map and the function plan: build it as given, and send back to the lead any planned function that cannot work as written. See each new test fail before its code exists, and say so in the report.

## Must

1. `POST /v1/sessions` with `{"email", "password"}` of a registered account, the email in any case or with surrounding spaces, answers 201 with `{"token": <string>, "expires_at": <RFC 3339>}`, the expiry exactly 24 hours after the clock's now and written in the configured time zone (`ROOMBOOKING_TIME_ZONE`, `config.Config.Location`), never `time.Local`. The token is 32 random bytes, base64url without padding (43 characters).
   Test: `tests/accounts/sign_in_positive_test.go`, sign up then sign in with `" ANN@example.com "` on a program whose configured zone differs from the machine's local zone and from UTC (for example `America/Sao_Paulo` or `Asia/Kolkata`), observing 201, the token length and alphabet, the expiry instant against the test clock, and the expiry text's offset equal to that zone's offset at that instant. Missing: with `time.Local` the offset is the machine's.
   Formatting an instant for a response is the boundary's job: `rest.Dependencies` gains `Location *time.Location`, passed from `config.Config.Location` by `app`, and one `rest` function formats every instant the API writes (`formatInstant(t time.Time) string`, RFC 3339 in that location). Later tasks call it for every instant.
2. A wrong password, an unknown email, and an email that fails the email rule all answer 401 `invalid_credentials` with `WWW-Authenticate: Bearer` and bodies equal except `instance` and `request_id`. An unknown email still runs one password verification, so its sign in takes as long as a wrong password's.
   Test: `tests/accounts/sign_in_negative_test.go`, one table for the three cases comparing bodies field by field; and one test timing a wrong password sign in and an unknown email sign in through the route, observing the unknown one takes at least half the wall time of the wrong one. Missing: the unknown email answers in about a millisecond and the timing test fails.
3. `GET /v1/me` with `Authorization: Bearer <token>` answers 200 with `{"id", "email", "role"}` of the token's account. The scheme word is matched without regard to case.
   Test: positive file, sign in then `GET /v1/me`, and a row with `bearer` in lower case. Missing: 404.
4. `GET /v1/me` answers 401 with `WWW-Authenticate: Bearer`: with no `Authorization` header, code `authorization_required`; with a header not of the form `Bearer <token>` (`Basic abc`, `Bearer`, `Bearer a b`), with an unknown token, and with a token whose 24 hours have passed (test clock moved 24 hours, and also 24 hours minus one second, which still answers 200), code `authorization_invalid`.
   Test: negative file, one table, a row per case. Missing: every row answers 200 or 404.
5. `DELETE /v1/sessions/current` with a valid token answers 204; that token then answers 401 `authorization_invalid` on `GET /v1/me`; a second token of the same account, from another sign in, still answers 200. Without a valid token it answers 401.
   Test: positive file for the success and the second token; negative file for the missing token. Missing: the signed out token still answers 200.
6. The sessions table stores the token's SHA-256 digest and never the token.
   Test: positive file, after sign in read the session row from the database file, observing the stored value equals `sha256(token)` and the token text appears in no column. Missing: no row.
7. At a person's sign in, their sessions whose expiry has passed are deleted; sessions of other people and unexpired ones stay.
   Test: positive file: sign in twice as A, move the clock 25 hours, sign in as B and then as A, read the sessions table, observing A's two old rows gone, A's new row and B's row present. Missing: four rows for A and B.
8. Every route added later that needs a signed in caller gets it from one place in `rest` that answers the 401s of Must 4.
   Test: covered by Must 4 through `GET /v1/me` and Must 5 through sign out, both using that one place.
9. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...`, and `go test -race ./...` pass.

## Context

You are `repo-implementer`, the only specialist; you own the whole repository and its git index. Do not edit `backlog/` or `ARCHITECTURE.md`. Do not commit until the lead accepts the task.

### Change map

Responsibility:
- `services/accounts/session.go`: `Caller`, `Session`, token generation and hashing, `SignIn`, `Authenticate`, `SignOut`, the session lifetime. `services/accounts/service.go`: the `Store` interface grows.
- `services/accounts/password.go`: verification runs under the hash limiter; the dummy hash for unknown emails.
- `repositories/accounts/sessions.go`: session queries. `repositories/accounts/users.go`: find a user by email.
- `migrations/00003_sessions.sql`, with a down step.
- `server/rest/sessions.go`: sign in and sign out routes and shapes. `server/rest/me.go`: `GET /v1/me`. `server/rest/auth.go`: reading the bearer token and the one wrapper that resolves the caller. `server/rest/problems.go`: `invalidCredentials`, `authorizationRequired`, `authorizationInvalid`, and their mapping.

Dependency: no new edge.

Boundary: `Authorization` header text -> token string (rest) -> `accounts.Caller` (accounts). `accounts.ErrInvalidCredentials` and `accounts.ErrUnauthenticated` -> problems (rest). A session row -> the service's session view (store).

Seam: the three routes through `testapp.New`; the test clock moved through the harness.

Reuse: `accounts.ParseEmail`, `verifyPassword`, `hashLimiter`, `Service`, `NewService`, `accountsrepo.Store`, `decodeJSON`, `writeJSON`, `writeProblem`, `toProblem`, `testapp.New` and its clock and database path. Library facilities: `crypto/sha256.Sum256`; `base64.RawURLEncoding`; `strings.Cut` and `strings.EqualFold` for the header.

### Schema

`sessions`: `id INTEGER PRIMARY KEY`, `user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE`, `token_hash BLOB NOT NULL UNIQUE`, `created_at INTEGER NOT NULL`, `expires_at INTEGER NOT NULL` (Unix seconds). Index on `user_id`. At most a few sessions per person.

### Function plan

Top, sign in handler: `decodeJSON`; `accounts.SignIn(ctx, email, password)`; map error or `writeJSON(201, sessionResponse)`.
Top, signed in routes: `s.signedIn(func(w, r, caller accounts.Caller))` returns an `http.HandlerFunc` that reads the token, calls `accounts.Authenticate`, writes the 401 problem on failure, else calls the inner function.

`services/accounts`
- `const sessionLifetime = 24 * time.Hour`; `const tokenBytes = 32`.
- `type Caller struct { ID UserID; Email Email; Role Role }`; `type Session struct { Token string; ExpiresAt time.Time }`.
- `var ErrInvalidCredentials`, `var ErrUnauthenticated`.
- `type StoredUser struct { Account Account; PasswordHash string }`; `type NewSession struct { UserID UserID; TokenHash [32]byte; CreatedAt, ExpiresAt time.Time }`; `type SessionOwner struct { Caller Caller; ExpiresAt time.Time }`.
- `Store` gains `FindUserByEmail(ctx, Email) (StoredUser, error)` returning `ErrUserNotFound` (unexported meaning, exported var is fine) when absent; `CreateSession(ctx, NewSession) error`; `DeleteExpiredSessions(ctx, UserID, now time.Time) error`; `FindSession(ctx, tokenHash [32]byte) (SessionOwner, error)` returning `ErrSessionNotFound`; `DeleteSession(ctx, tokenHash [32]byte) error`.
- `func (s *Service) SignIn(ctx context.Context, rawEmail, rawPassword string) (Session, error)`: `ParseEmail` (failure: verify against `dummyPasswordHash` and return `ErrInvalidCredentials`); `FindUserByEmail` (not found: same); `s.verify(ctx, hash, password)` (mismatch: `ErrInvalidCredentials`); `DeleteExpiredSessions`; `newToken`; `CreateSession` with the hash, now, now plus `sessionLifetime`; return the session.
- `func (s *Service) verify(ctx context.Context, encoded, password string) (bool, error)`: under the limiter, `verifyPassword`.
- `const dummyPasswordHash`: a valid encoded hash of a random password, generated once with this code's own encoder and pasted as a constant.
- `func newToken(random io.Reader) (token string, hash [32]byte, err error)`; `func hashToken(token string) [32]byte`.
- `func (s *Service) Authenticate(ctx context.Context, token string) (Caller, error)`: empty token is `ErrUnauthenticated`; `FindSession(hashToken(token))`; not found or `ExpiresAt` not after now is `ErrUnauthenticated`; else the caller.
- `func (s *Service) SignOut(ctx context.Context, token string) error`: `DeleteSession(hashToken(token))`.

`repositories/accounts`: the five methods above, each one statement.

`server/rest`
- `func bearerToken(r *http.Request) (string, error)`: no header is an `authorizationRequired` problem; anything but exactly two space separated parts with a `bearer` scheme is `authorizationInvalid`.
- `signedIn` as above; `toProblem` maps `ErrInvalidCredentials` to `invalidCredentials` and `ErrUnauthenticated` to `authorizationInvalid`.
- Sign out reads the token through `bearerToken`, authenticates it through `signedIn`, then calls `SignOut`.

Quoted from the user: "People sign up with email and password and sign in for a token: random, stored only as its hash, 24 hours, with sign out."

Quoted from the user's global instructions (`~/.claude-kokage/CLAUDE.md`): "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

## Report

Answer each Must by number: the test name, its result, and that it failed before its code. List the files created or changed. Give the final output of the commands in Must 9.
