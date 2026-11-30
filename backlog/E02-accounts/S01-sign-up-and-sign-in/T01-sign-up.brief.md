# Brief: E02/S01/T01 Sign up

## Must

1. `POST /accounts` with JSON `{"email": "...", "password": "..."}` answers 201 with JSON `{"id": <integer>, "email": "<stored email>"}`, and an `accounts` row exists for it.
2. The email is stored lowercased. A second sign up with the same email in any casing answers 409 `email_taken`, decided by the unique constraint on the column, never by a lookup before the insert.
3. An email is refused 422 `invalid_email` when `net/mail.ParseAddress` refuses it, when the parsed address has a display name or differs from the raw input (angle brackets, comments, surrounding spaces), or when it is longer than 254 bytes. Check the `net/mail` documentation for other forms it accepts that a bare address excludes, refuse those too, and list them in the report.
4. A password shorter than 12 or longer than 128 Unicode code points is refused 422 `password_length`.
5. A body that is not JSON, has trailing data after the object, has an unknown field, or lacks `email` or `password` answers 400 `request_invalid`; for a missing or unknown field, `errors` holds one entry naming that field. A body read past 16 KiB answers 413 `payload_too_large`.
6. The stored password is `pbkdf2-sha256$600000$<salt>$<key>`, salt and key in unpadded base64url, the salt 16 bytes from the random source, the key 32 bytes, from `crypto/pbkdf2` with SHA-256. The password itself is never stored or logged.
7. At most `runtime.NumCPU()` hashes run at once; a request waiting for a slot stops waiting when its context ends, and that is an error, not a hash.
8. The accounts table comes from a new reversible goose migration `migrations/00002_accounts.sql`: `id INTEGER PRIMARY KEY`, `email TEXT NOT NULL UNIQUE`, `password_hash TEXT NOT NULL`, `role TEXT NOT NULL CHECK (role IN ('person', 'admin'))`, `created_at INTEGER NOT NULL` (UTC Unix seconds). A new account has role `person` and its created time from the clock.
9. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...` pass. One signed commit holds the task.

## Context

You are `roombooking-implementer`, the only specialist; you own the whole repository and every commit. The lead owns `backlog/`: do not edit it. Read `ARCHITECTURE.md` first; its Accounts and Errors decisions bind this task.

### Change map

- **Responsibility.** `services/accounts/` (new package): `account.go` (account id, email, role, account types and the email rule), `password.go` (the password length rule, the hasher and its hash format), `errors.go` (the product errors), `service.go` (the store port, the clock port, the service and `SignUp`). `repositories/accounts/store.go` (new package): the SQL for accounts and turning a unique violation into `accounts.ErrEmailTaken`. `server/rest/accounts.go`: the sign up route. `server/rest/json.go`: decoding a request body and writing a JSON response, for every later route too. `server/rest/problem.go`: the three new codes and their mapping in `toAppError`. `app/app.go`: wiring.
- **Dependency.** rest -> accounts. accounts store -> accounts. app -> accounts, accounts store. accounts imports no project package. The store never imports rest; rest never imports the store.
- **Boundary.** Request JSON becomes `accounts.SignUpRequest` in rest; the email and password become domain values only through `accounts.ParseEmail` and `accounts.NewPassword`, inside the service. Rows become `accounts.Account` in the store. A SQLite unique violation becomes `accounts.ErrEmailTaken` in the store. Product errors become problems only in `toAppError`.
- **Seam.** `POST /accounts`.
- **Reuse.** `rest.WriteProblem`, `rest.NewAppError`, `rest.FieldError`, `rest.ProblemCodeRequestInvalid`, `rest.ProblemCodePayloadTooLarge`, `rest.Dependencies`, `rest.NewHandler` (`server/rest/`); `app.Clock`, `app.Build` (`app/app.go`); `migrations.FS` (`migrations/migrations.go`). Library facilities: `net/mail.ParseAddress`, `unicode/utf8.RuneCountInString`, `crypto/pbkdf2` (read its signature with `go doc crypto/pbkdf2`), `crypto/sha256`, `crypto/rand.Reader`, `encoding/base64.RawURLEncoding`, `encoding/json.Decoder` with `DisallowUnknownFields`, `*http.MaxBytesError`, `database/sql`. How modernc.org/sqlite reports a unique violation is for you to find by running it.

### Function plan

```go
// services/accounts/service.go
type Clock interface{ Now() time.Time }

type Store interface {
	// CreateAccount returns ErrEmailTaken when the email is already stored.
	CreateAccount(ctx context.Context, account NewAccount) (Account, error)
}

type Service struct {
	store  Store
	hasher *PasswordHasher
	clock  Clock
}

func NewService(store Store, hasher *PasswordHasher, clock Clock) *Service

type SignUpRequest struct{ Email, Password string }

func (s *Service) SignUp(ctx context.Context, request SignUpRequest) (Account, error) {
	email, err := ParseEmail(request.Email)         // ErrInvalidEmail
	password, err := NewPassword(request.Password)   // ErrPasswordLength
	hash, err := s.hasher.Hash(ctx, password)        // context end while waiting, random source failure
	return s.store.CreateAccount(ctx, NewAccount{Email: email, PasswordHash: hash, Role: RolePerson, CreatedAt: s.clock.Now()})
}
```

```go
// services/accounts/account.go
type AccountID int64
type Email string
type Role string
const ( RolePerson Role = "person"; RoleAdmin Role = "admin" )
const maxEmailBytes = 254

type Account struct {
	ID        AccountID
	Email     Email
	Role      Role
	CreatedAt time.Time
}
type NewAccount struct {
	Email        Email
	PasswordHash PasswordHash
	Role         Role
	CreatedAt    time.Time
}

func ParseEmail(raw string) (Email, error) // lowercased on success; ErrInvalidEmail otherwise
```

```go
// services/accounts/password.go
const ( minPasswordRunes = 12; maxPasswordRunes = 128; pbkdf2Iterations = 600000; saltBytes = 16; keyBytes = 32 )

type Password struct{ value string } // only NewPassword makes one; it has no String method that reveals it
type PasswordHash string

func NewPassword(raw string) (Password, error) // ErrPasswordLength

type PasswordHasher struct {
	slots  chan struct{}
	random io.Reader
}
func NewPasswordHasher(maxConcurrent int, random io.Reader) *PasswordHasher
func (h *PasswordHasher) Hash(ctx context.Context, password Password) (PasswordHash, error) // waits for a slot or ctx; reads the salt; derives; encodes
func deriveKey(password Password, salt []byte) ([]byte, error)
func encodeHash(salt, key []byte) PasswordHash
```

```go
// services/accounts/errors.go
var ( ErrInvalidEmail = errors.New(...); ErrPasswordLength = errors.New(...); ErrEmailTaken = errors.New(...) )
```

```go
// repositories/accounts/store.go
type Store struct{ db *sql.DB }
func NewStore(db *sql.DB) *Store
func (s *Store) CreateAccount(ctx context.Context, account accounts.NewAccount) (accounts.Account, error)
func isUniqueViolation(err error) bool
```

```go
// server/rest/json.go
// decodeJSONBody decodes exactly one JSON object into dst: unknown field, trailing data, or bad JSON gives a request_invalid AppError (naming the field where there is one); *http.MaxBytesError gives payload_too_large.
func decodeJSONBody(r *http.Request, dst any) error
func writeJSON(w http.ResponseWriter, r *http.Request, status int, value any) // an encode failure is logged

// server/rest/accounts.go
type signUpBody struct{ Email *string `json:"email"`; Password *string `json:"password"` }
type accountResponse struct{ ID int64 `json:"id"`; Email string `json:"email"` }
func signUpHandler(service *accounts.Service) http.HandlerFunc // decode; missing field -> request_invalid naming it; SignUp; error -> WriteProblem; else 201
```

`rest.Dependencies` gains `Accounts *accounts.Service`; `NewHandler` registers `POST /accounts`. `toAppError` maps `ErrInvalidEmail` to 422 `invalid_email`, `ErrPasswordLength` to 422 `password_length`, `ErrEmailTaken` to 409 `email_taken`, with `errors.Is`, each with a detail sentence; every other error passes through unchanged. `app.Build` makes the store, `NewPasswordHasher(runtime.NumCPU(), rand.Reader)`, and the service with its clock.

### Rules

From the user, this session: "Hash passwords with PBKDF2 from the standard library, password length 12 to 128." "Never run a docker command here." "Git: init on main, signed commits, no push." Lint with `bin/golangci-lint`, never `~/go/bin/golangci-lint`.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`." "A file over 1000 lines is full, tests included."

Write no tests: the user approved none. Work from the coder card of `meganeko-ai-workflows:coding-practices`; load `meganeko-ai-workflows:git-command` before the commit.

## Report

Answer each Must by number; for 1 to 5 and 8 give the request or command you ran and what came back. For each What Breaks line under "A Server That Accepts Requests", "A Store", and "Input Checked By A Library Call", name the function that handles it, or say why it does not apply.
