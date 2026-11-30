# Brief: E02/S01/T02 Sign in, authenticated requests, sign out

## Must

1. Migration `00002_sessions.sql` creates `sessions(token_hash TEXT PRIMARY KEY, account_id INTEGER NOT NULL REFERENCES accounts(id), created_at INTEGER NOT NULL, expires_at INTEGER NOT NULL)` and an index on `expires_at`; its down step drops both.
2. `POST /sessions` with `{"email","password"}` matching an account answers 201 with `{"token": "<43 char base64url>", "expires_at": "<RFC 3339 in the system time zone>"}`, exactly 24 h after sign in.
3. The token is 32 bytes from the random source, unpadded base64url. The `sessions` row holds the lowercase hex SHA-256 of the token string, never the token; the token appears in no log.
4. A wrong password, an unknown email, and an email that does not parse all answer 401 `invalid_credentials` with the same `title` and `detail`, and `WWW-Authenticate: Bearer`. An unknown email runs one PBKDF2 derivation against a fixed dummy hash, so its answer takes as long as a wrong password (show both timings).
5. A missing field, unknown field, or non JSON body on `POST /sessions` is refused 400 `invalid_request`, the same as sign up.
6. `DELETE /sessions/current` with a valid `Authorization: Bearer <token>` answers 204 and deletes that session; the same token then answers 401 `unauthenticated`. Other sessions of the same account keep working.
7. `DELETE /sessions/current` with no `Authorization` header, a scheme other than `Bearer` (the scheme compares case insensitively), a token that is not 43 base64url characters, an unknown token, or a token whose `expires_at` is at or before now (shown with a stand in clock in a scratch entry in an ignored folder, deleted afterwards) answers 401 `unauthenticated` with `WWW-Authenticate: Bearer`.
8. Every protected route added later goes through the same authentication function, which hands the handler the authenticated caller as a parameter, never through the request context.
9. `GET /sessions` answers 405 with `Allow: POST`; `GET /sessions/current` answers 405 with `Allow: DELETE`.
10. `go build ./...`, `go vet ./...`, `bin/golangci-lint.exe run ./...` pass; one signed commit on `main` following the `meganeko-ai-workflows:git-command` skill. Do not push.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. Read `ARCHITECTURE.md` (Defaults: Sessions, Accounts, Errors). No tests: the user asked for none. Work from the Coder Card of `meganeko-ai-workflows:coding-practices`.

Quoted from the user: "People sign up with email and password and sign in for a token: random, stored only as its hash, 24 hours, with sign out." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

### Change map

- **Responsibility.** `services/accounts`: sign in, password verification, tokens, session expiry, authentication, sign out. `repositories/accounts`: credential lookup and session rows. `migrations`: the sessions table. `server/rest`: the two routes, the bearer header parsing, the authentication wrapper, two problem codes. `app`: passing the system location to rest.
- **Dependency.** No new edge. rest -> accounts; accounts store -> accounts.
- **Boundary.** Bearer header to a raw token string in rest; raw token to `accounts.SessionKey` (its hash) in accounts; rows to `accounts.Credentials` and `accounts.SessionRecord` in the store; `time.Time` to RFC 3339 in the system zone in rest.
- **Seam.** `POST /sessions` and `DELETE /sessions/current` on the running binary.
- **Reuse.** `accounts.ParseEmail` (`services/accounts/email.go`), `passwordHasher` and its slots, `pbkdf2Iterations`, `saltBytes`, `keyBytes`, `passwordHashScheme` (`services/accounts/hasher.go`), `Service`, `Store` (`services/accounts/service.go`), `Store` (`repositories/accounts/store.go`), `decodeJSON`, `writeJSON` (`server/rest/json.go`), `WriteProblem`, `NewAppError`, `toAppError` (`server/rest/problems.go`), `allowedMethods`, `Dependencies` (`server/rest/routes.go`), `handleSignUp` as the pattern (`server/rest/accounts.go`). Library: `crypto/subtle.ConstantTimeCompare`, `crypto/sha256.Sum256`, `encoding/hex`, `encoding/base64.RawURLEncoding`, `io.ReadFull` on the service's random source, `strings.EqualFold` for the scheme.

### Function plan

`services/accounts/`

```go
// session.go
const sessionLifetime = 24 * time.Hour
const tokenBytes = 32
type Token struct{ value string }      // String and LogValue redact; Value() string for rest to write once
type SessionKey string                 // lowercase hex SHA-256 of the token string
type Session struct{ Token Token; ExpiresAt time.Time }
type NewSession struct{ Key SessionKey; AccountID AccountID; CreatedAt, ExpiresAt time.Time }
type SessionRecord struct{ AccountID AccountID; Email Email; ExpiresAt time.Time }
type Caller struct{ AccountID AccountID; Email Email; Session SessionKey }
type SignInInput struct{ Email, Password string }
type Credentials struct{ AccountID AccountID; PasswordHash PasswordHash }

func newToken(random io.Reader) (Token, error)
func sessionKeyOf(raw string) SessionKey
func parseToken(raw string) (Token, bool)               // 43 chars, decodes to 32 bytes
func isExpired(expiresAt, now time.Time) bool           // expiresAt <= now

// errors.go: add
var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrUnauthenticated   = errors.New("unauthenticated")
var ErrAccountNotFound   = errors.New("account not found")   // store to service only
var ErrSessionNotFound   = errors.New("session not found")   // store to service only

// Store gains:
//   FindCredentials(ctx, email Email) (Credentials, error)   ErrAccountNotFound when none
//   CreateSession(ctx, session NewSession) error
//   FindSession(ctx, key SessionKey) (SessionRecord, error)  ErrSessionNotFound when none
//   DeleteSession(ctx, key SessionKey) error

func (s *Service) SignIn(ctx context.Context, input SignInInput) (Session, error)
//   email, err := ParseEmail(input.Email)                      -> ErrInvalidCredentials
//   credentials, err := s.store.FindCredentials(ctx, email)
//     ErrAccountNotFound -> s.hasher.verify(ctx, input.Password, dummyPasswordHash), then ErrInvalidCredentials
//   matches, err := s.hasher.verify(ctx, input.Password, credentials.PasswordHash)   !matches -> ErrInvalidCredentials
//   return s.startSession(ctx, credentials.AccountID)

func (s *Service) startSession(ctx context.Context, accountID AccountID) (Session, error)
//   token := newToken(s.random); now := s.now()
//   s.store.CreateSession(ctx, NewSession{Key: sessionKeyOf(token.value), AccountID, CreatedAt: now, ExpiresAt: now.Add(sessionLifetime)})

func (s *Service) Authenticate(ctx context.Context, rawToken string) (Caller, error)
//   token, ok := parseToken(rawToken)                          !ok -> ErrUnauthenticated
//   record, err := s.store.FindSession(ctx, sessionKeyOf(token.value))   ErrSessionNotFound -> ErrUnauthenticated
//   isExpired(record.ExpiresAt, s.now())                        -> ErrUnauthenticated
//   return Caller{record.AccountID, record.Email, key}

func (s *Service) SignOut(ctx context.Context, caller Caller) error   // s.store.DeleteSession(ctx, caller.Session)

// hasher.go: add
const dummyPasswordHash PasswordHash = "..."   // a valid encoding of the current scheme; matches no password
func (h *passwordHasher) verify(ctx context.Context, password string, stored PasswordHash) (bool, error)
//   acquire a slot as hash does; decodePasswordHash; derive with the stored iterations and salt; ConstantTimeCompare
func decodePasswordHash(stored PasswordHash) (salt, key []byte, iterations int, err error)
```

`Service` keeps the random source it is given (`NewService` signature unchanged) for tokens as well as salts.

`repositories/accounts/store.go`: the four methods above; `FindSession` joins `accounts` for the email. Times as UTC unix seconds.

`server/rest/`

```go
// auth.go
type callerHandler func(w http.ResponseWriter, r *http.Request, caller accounts.Caller)
func authenticated(service *accounts.Service, handler callerHandler) http.HandlerFunc
//   token, ok := bearerToken(r.Header.Get("Authorization"))   !ok -> WriteProblem Unauthenticated
//   caller, err := service.Authenticate(r.Context(), token)    -> WriteProblem(err)
//   handler(w, r, caller)
func bearerToken(header string) (string, bool)

// sessions.go
type signInRequest struct{ Email, Password *string }               // json "email", "password"
type sessionResponse struct{ Token string; ExpiresAt string }      // json "token", "expires_at"
func handleSignIn(service *accounts.Service, location *time.Location) http.HandlerFunc
func handleSignOut(service *accounts.Service) callerHandler        // 204

// problems.go: InvalidCredentials (401), Unauthenticated (401); toAppError maps
// accounts.ErrInvalidCredentials and accounts.ErrUnauthenticated.
// routes.go: Dependencies gains Location *time.Location (app passes cfg.Location);
// POST /sessions, DELETE /sessions/current; allowedMethods knows both paths.
```

A planned function that cannot work as written comes back to the lead unchanged, with the reason.

## Report

Each Must by number with the request or command and what came back: the 201 body, the stored session row beside the token's SHA-256, each 401 body and header, the two timings of Must 4, the expired token run, the 405 headers. Name the function that handles each What Breaks line for a server and a store, or why it does not apply. The commit hash.
