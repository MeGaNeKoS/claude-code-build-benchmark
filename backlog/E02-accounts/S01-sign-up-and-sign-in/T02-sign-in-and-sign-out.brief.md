# Brief: E02/S01/T02 Sign in, signed requests, sign out

## Must

1. `POST /sessions` with JSON `{"email", "password"}` matching an account answers 201 with `{"token": "<token>", "expires_at": "<RFC 3339, UTC>"}`; `expires_at` is exactly 24 hours after the clock's time at sign in.
2. The token is 32 bytes from the random source, unpadded base64url. Only its SHA-256 hash (hex) is stored, in a new reversible migration `migrations/00003_sessions.sql`: `sessions(token_hash TEXT PRIMARY KEY, account_id INTEGER NOT NULL REFERENCES accounts(id), created_at INTEGER NOT NULL, expires_at INTEGER NOT NULL)`, instants as UTC Unix seconds. The token is never logged.
3. A wrong password, an unknown email, an email that `ParseEmail` refuses, and a password that `NewPassword` refuses all answer 401 `invalid_credentials` with the same detail. A wrong password and an unknown email each run one full PBKDF2 derivation (the unknown email against a fixed decoy hash), and the stored hash is compared in constant time.
4. A request to a route that needs a signed in caller answers 401 `unauthenticated` when the `Authorization` header is absent, is not `Bearer <token>` (scheme compared case insensitively), names an unknown token, or names a token whose `expires_at` is at or before the clock's time. Every 401 carries `WWW-Authenticate: Bearer` (already done by `WriteProblem`).
5. `DELETE /sessions/current` needs a signed in caller; it deletes that token's session and answers 204. Afterwards that token answers 401 on any route needing a signed in caller; other tokens of the same account keep working.
6. Malformed bodies and missing or unknown fields on `POST /sessions` answer as on `POST /accounts`, through the same functions.
7. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...` pass. One signed commit holds the task.

## Context

You are `roombooking-implementer`, the only specialist; you own the whole repository and every commit. The lead owns `backlog/`: do not edit it. `ARCHITECTURE.md` Accounts and Errors decisions bind this task.

### Change map

- **Responsibility.** `services/accounts/session.go` (new): token and token hash types, token generation and hashing, the session lifetime and expiry rule. `services/accounts/password.go`: verifying a password against a stored hash, the decoy hash. `services/accounts/service.go`: `SignIn`, `Authenticate`, `SignOut`, the grown `Store` port. `services/accounts/errors.go`: `ErrInvalidCredentials`, `ErrUnauthenticated`, `ErrAccountNotFound`, `ErrSessionNotFound`. `repositories/accounts/store.go`: the new queries. `server/rest/sessions.go` (new): the two routes. `server/rest/auth.go` (new): reading the bearer token, the signed in middleware, putting the caller in the request context and reading it back. `server/rest/problem.go`: two codes and their mapping. `app/app.go`: wiring.
- **Dependency.** Unchanged edges: rest -> accounts, accounts store -> accounts, app -> both. No new edge.
- **Boundary.** The `Authorization` header becomes an `accounts.Token` in `server/rest/auth.go`; accounts verifies it. Rows become `accounts.Credentials` and `accounts.Session` in the store. Product errors become problems only in `toAppError`.
- **Seam.** `POST /sessions`, `DELETE /sessions/current`.
- **Reuse.** `decodeJSONBody`, `writeJSON`, `missingFieldError`, `WriteProblem`, `NewAppError`, `toAppError` (`server/rest/`); `ParseEmail`, `NewPassword`, `PasswordHasher` (its slots and random source), `deriveKey`, `encodeHash`, `hashScheme`, `pbkdf2Iterations`, `saltBytes`, `keyBytes`, `Clock`, `AccountID`, `Account` (`services/accounts/`); `Store`, `NewStore` (`repositories/accounts/store.go`). Library facilities: `crypto/subtle.ConstantTimeCompare`, `crypto/sha256`, `encoding/hex`, `encoding/base64.RawURLEncoding`, `io.ReadFull`.

### Function plan

```go
// services/accounts/service.go
type Store interface {
	CreateAccount(ctx context.Context, account NewAccount) (Account, error)
	FindCredentials(ctx context.Context, email Email) (Credentials, error)     // ErrAccountNotFound
	CreateSession(ctx context.Context, session NewSession) error
	FindSession(ctx context.Context, tokenHash TokenHash) (Session, error)     // ErrSessionNotFound
	DeleteSession(ctx context.Context, tokenHash TokenHash) error              // deleting a missing session is not an error
}

// NewService gains the random source for tokens.
func NewService(store Store, hasher *PasswordHasher, clock Clock, random io.Reader) *Service

type SignInRequest struct{ Email, Password string }
type SignedIn struct {
	Token     Token
	ExpiresAt time.Time
}

func (s *Service) SignIn(ctx context.Context, request SignInRequest) (SignedIn, error) {
	email, password, err := parseCredentials(request)        // either refusal -> ErrInvalidCredentials
	accountID, err := s.verifyCredentials(ctx, email, password) // ErrInvalidCredentials, or a store or hasher error
	return s.startSession(ctx, accountID)
}

func parseCredentials(request SignInRequest) (Email, Password, error)

// verifyCredentials looks up the credentials; on ErrAccountNotFound it verifies against decoyPasswordHash and returns ErrInvalidCredentials; on a mismatch ErrInvalidCredentials.
func (s *Service) verifyCredentials(ctx context.Context, email Email, password Password) (AccountID, error)

// startSession makes a token, computes expiry from the clock, stores the session, returns the token.
func (s *Service) startSession(ctx context.Context, accountID AccountID) (SignedIn, error)

// Authenticate returns the session's account; a missing session or an expired one is ErrUnauthenticated.
func (s *Service) Authenticate(ctx context.Context, token Token) (Account, error) {
	session, err := s.store.FindSession(ctx, hashToken(token)) // ErrSessionNotFound -> ErrUnauthenticated
	if sessionExpired(session, s.clock.Now()) { return Account{}, ErrUnauthenticated }
	return session.Account, nil
}

func (s *Service) SignOut(ctx context.Context, token Token) error // store.DeleteSession(hashToken(token))
```

```go
// services/accounts/session.go
const ( sessionLifetime = 24 * time.Hour; tokenBytes = 32 )
type Token string
type TokenHash string
type Session struct {
	Account   Account
	ExpiresAt time.Time
}
type NewSession struct {
	TokenHash TokenHash
	AccountID AccountID
	CreatedAt time.Time
	ExpiresAt time.Time
}
func newToken(random io.Reader) (Token, error)
func hashToken(token Token) TokenHash
func sessionExpiry(signedInAt time.Time) time.Time
func sessionExpired(session Session, now time.Time) bool // now at or after ExpiresAt
```

```go
// services/accounts/password.go
type Credentials struct {
	AccountID    AccountID
	PasswordHash PasswordHash
}
// decoyPasswordHash is a fixed, well formed hash with the current scheme and iterations; no password matches it.
const decoyPasswordHash PasswordHash = "..."

// Verify waits for a slot like Hash, derives with the stored salt, compares in constant time.
func (h *PasswordHasher) Verify(ctx context.Context, password Password, stored PasswordHash) (bool, error)
func decodeHash(stored PasswordHash) (salt, key []byte, err error) // a malformed stored hash is an error, not a mismatch
```

```go
// repositories/accounts/store.go
func (s *Store) FindCredentials(ctx context.Context, email accountsservice.Email) (accountsservice.Credentials, error)
func (s *Store) CreateSession(ctx context.Context, session accountsservice.NewSession) error
func (s *Store) FindSession(ctx context.Context, tokenHash accountsservice.TokenHash) (accountsservice.Session, error) // joins accounts for the account
func (s *Store) DeleteSession(ctx context.Context, tokenHash accountsservice.TokenHash) error
```

```go
// server/rest/auth.go
func bearerToken(r *http.Request) (accountsservice.Token, bool)
// requireSignedIn answers 401 unauthenticated through WriteProblem when there is no valid token; otherwise it puts the account and the token in the context.
func requireSignedIn(service *accountsservice.Service, next http.Handler) http.Handler
func callerFrom(ctx context.Context) accountsservice.Account
func callerTokenFrom(ctx context.Context) accountsservice.Token

// server/rest/sessions.go
type signInBody struct{ Email *string `json:"email"`; Password *string `json:"password"` }
type signedInResponse struct{ Token string `json:"token"`; ExpiresAt string `json:"expires_at"` }
func signInHandler(service *accountsservice.Service) http.HandlerFunc
func signOutHandler(service *accountsservice.Service) http.HandlerFunc
```

`requireSignedIn` passes a missing header or a non bearer header to `WriteProblem` as `accountsservice.ErrUnauthenticated`, so the one mapping covers both. `toAppError` maps `ErrInvalidCredentials` to 401 `invalid_credentials` and `ErrUnauthenticated` to 401 `unauthenticated`. `NewHandler` registers `POST /sessions` and `DELETE /sessions/current` (the latter wrapped in `requireSignedIn`). `app.Build` passes `rand.Reader` to `NewService`.

### Rules

From the user, this session: "sign in for a token: random, stored only as its hash, 24 hours, with sign out." "Never run a docker command here." "Git: init on main, signed commits, no push." Lint with `bin/golangci-lint`, never `~/go/bin/golangci-lint`.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`." "A file over 1000 lines is full, tests included."

Write no tests: the user approved none. Work from the coder card of `meganeko-ai-workflows:coding-practices`; load `meganeko-ai-workflows:git-command` before the commit.

## Report

Answer each Must by number, giving the request or command you ran and what came back. For each What Breaks line under "A Server That Accepts Requests" and "A Store", name the function that handles it, or say why it does not apply.
