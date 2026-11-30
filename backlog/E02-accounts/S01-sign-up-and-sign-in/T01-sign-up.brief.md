# Brief: E02/S01/T01 Sign up

## Must

1. A `migrations` package at `migrations/` embeds its `.sql` files, and `sqlite.Open` applies every pending migration through goose after the ping and before returning. The first migration, `00001_accounts.sql`, creates `accounts(id INTEGER PRIMARY KEY, email TEXT NOT NULL UNIQUE, password_hash TEXT NOT NULL, created_at INTEGER NOT NULL)` and its down step drops it. After startup the database holds the table and goose's version table. A migration that fails stops startup with exit 1 and a log line naming the failure; the pool is closed before `Open` returns the error.
2. `POST /accounts` with `{"email": "...", "password": "..."}` answers 201 with `{"id": <int>, "email": "<normalized>"}`. Normalized means trimmed of surrounding white space and lowercased.
3. The `password_hash` column holds `pbkdf2-sha256$600000$<salt>$<key>` with the 16 byte salt and the 32 byte key in unpadded base64url; the password itself is stored nowhere and logged nowhere. Two sign ups with the same password store different salts.
4. After normalizing: an email longer than 254 characters, one that `net/mail.ParseAddress` refuses, or one whose parsed `Address` differs from it or has a `Name` (so `Bob <b@x.io>` is refused), is refused 400 `invalid_field` with an `errors` entry whose `field` is `email`.
5. A password of fewer than 12 or more than 128 Unicode code points is refused 400 `invalid_field` with an `errors` entry whose `field` is `password`; 12 and 128 are accepted. When both fields are invalid, both entries are present.
6. An email already registered, in any letter case, is refused 409 `email_taken`. The database's unique constraint decides it, not a read before the insert: with two concurrent sign ups for one email, exactly one gets 201.
7. A body that is not JSON, holds an unknown field, holds trailing data after the object, or lacks `email` or `password`, is refused 400 `invalid_request`. A body streaming past 64 KiB without a `Content-Length` is refused 413 `request_too_large`.
8. At most `runtime.GOMAXPROCS(0)` password hashes run at once; a request waiting for a slot gives up when its context ends.
9. `GET /accounts` (a method `POST /accounts` does not serve) answers 405 `method_not_allowed` with `Allow: POST`, and the 404 and 405 answers of the existing routes still hold.
10. `go build ./...`, `go vet ./...`, `bin/golangci-lint.exe run ./...` pass; one signed commit on `main` following the `meganeko-ai-workflows:git-command` skill. Do not push.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. Read `ARCHITECTURE.md` (Defaults: Accounts, Errors, Storage) before you start. No tests: the user asked for none. Work from the Coder Card of `meganeko-ai-workflows:coding-practices`.

Quoted from the user: "Hash passwords with PBKDF2 from the standard library, password length 12 to 128." "Libraries: modernc.org/sqlite, goose, and the standard library for the rest." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

### Change map

- **Responsibility.** `migrations`: the embedded SQL files. `infrastructure/sqlite`: applying them at open. `services/accounts`: email and password rules, hashing, sign up. `repositories/accounts`: the accounts insert and its row mapping. `server/rest`: the sign up route, JSON decoding and encoding, the new problem codes and their mapping. `app`: wiring the store and service.
- **Dependency.** sqlite -> migrations; accounts store -> accounts; rest -> accounts; app -> accounts, accounts store. All are in `ARCHITECTURE.md`. `services/accounts` imports no project package; the store never imports `modernc.org/sqlite`.
- **Boundary.** JSON body to `accounts.SignUpInput` (raw strings) in rest; raw strings to `accounts.Email` and `accounts.Password` in accounts; `accounts.NewAccount` to a row and a row to `accounts.Account` in the store (times as UTC unix seconds); product errors to problem+json in rest's `toAppError`.
- **Seam.** `POST /accounts` on the running binary.
- **Reuse.** `rest.WriteProblem`, `rest.NewAppError`, `rest.FieldError`, `rest.Dependencies`, `rest.NewHandler`, `allowedMethods` in `server/rest/routes.go`; `toAppError` in `server/rest/problems.go`; `sqlite.Open` in `infrastructure/sqlite/sqlite.go`; `app.Build` in `app/app.go`. Library: `crypto/pbkdf2.Key(sha256.New, password, salt, 600000, 32)`, `io.ReadFull` on the random source for the salt, `encoding/base64.RawURLEncoding`, `net/mail.ParseAddress`, `unicode/utf8.RuneCountInString`, `json.Decoder.DisallowUnknownFields`, `errors.As` with `*http.MaxBytesError`, goose over `migrations.Files`.

### Function plan

`services/accounts/`

```go
type AccountID int64
type Email string                 // normalized; only ParseEmail makes one
type Password struct{ value string } // LogValue and String never show the value
type PasswordHash string          // the encoded form of Must 3

type Account struct {
	ID        AccountID
	Email     Email
	CreatedAt time.Time
}
type NewAccount struct {
	Email        Email
	PasswordHash PasswordHash
	CreatedAt    time.Time
}
type SignUpInput struct{ Email, Password string }

// errors.go
var ErrEmailTaken = errors.New("email already registered")
type FieldProblem struct{ Field, Reason string }
type InvalidInputError struct{ Problems []FieldProblem }   // Error() lists the fields, never a value
func (e *InvalidInputError) Error() string

// Store is what the service needs; repositories/accounts implements it.
type Store interface {
	CreateAccount(ctx context.Context, account NewAccount) (Account, error) // ErrEmailTaken on a taken email
}

type Service struct { /* store, hasher, now */ }
func NewService(store Store, random io.Reader, now func() time.Time, maxConcurrentHashes int) *Service

func (s *Service) SignUp(ctx context.Context, input SignUpInput) (Account, error)
//   email, password, err := parseSignUp(input)        -> *InvalidInputError
//   hash, err := s.hasher.hash(ctx, password)          -> ctx error or random source error
//   return s.store.CreateAccount(ctx, NewAccount{Email: email, PasswordHash: hash, CreatedAt: s.now()})

func parseSignUp(input SignUpInput) (Email, Password, error)  // runs both parsers, collects every FieldProblem
func ParseEmail(raw string) (Email, error)                     // Must 4; returns a FieldProblem reason
func ParsePassword(raw string) (Password, error)               // Must 5

// hasher.go
type passwordHasher struct { /* slots chan struct{}, random io.Reader */ }
func newPasswordHasher(random io.Reader, maxConcurrent int) *passwordHasher
func (h *passwordHasher) hash(ctx context.Context, password Password) (PasswordHash, error)
//   acquire a slot or return ctx.Err(); release it on every exit
//   salt from the random source; derive; encode
func encodePasswordHash(salt, key []byte) PasswordHash
```

Name the 600000, 16, 32, 12, 128, and 254 as constants beside the rule that owns each. `ParseEmail` and `ParsePassword` are exported because the admin bootstrap (E02/S01/T04) reuses them.

`repositories/accounts/store.go`

```go
type Store struct{ db *sql.DB }
func NewStore(db *sql.DB) *Store
func (s *Store) CreateAccount(ctx context.Context, account accounts.NewAccount) (accounts.Account, error)
// One INSERT ... ON CONFLICT(email) DO NOTHING RETURNING id; no row back means accounts.ErrEmailTaken.
```

`server/rest/`

```go
// json.go
func decodeJSON(r *http.Request, target any) error   // Must 7; returns *AppError (InvalidRequest or RequestTooLarge)
func writeJSON(w http.ResponseWriter, r *http.Request, status int, body any)

// accounts.go
type signUpRequest struct{ Email, Password *string }   // json tags "email", "password"; nil means missing
type accountResponse struct{ ID int64; Email string } // json tags "id", "email"
func handleSignUp(service *accounts.Service) http.HandlerFunc
//   decodeJSON -> require both fields -> service.SignUp -> writeJSON 201, or WriteProblem

// problems.go: add InvalidRequest (400), InvalidField (400), EmailTaken (409).
// toAppError maps accounts.ErrEmailTaken to EmailTaken and *accounts.InvalidInputError
// to InvalidField with one FieldError per problem (code "invalid", detail the reason).

// routes.go: Dependencies gains `Accounts *accounts.Service`; NewHandler routes POST /accounts;
// allowedMethods knows /accounts.
```

`app.Build` builds `accountsrepo.NewStore(db)` and `accounts.NewService(store, rand.Reader, time.Now, runtime.GOMAXPROCS(0))` and passes the service in `rest.Dependencies`. Import the two `accounts` packages under aliases that name the layer.

A planned function that cannot work as written comes back to the lead unchanged, with the reason.

## Report

Each Must by number with the request or command and what came back: the 201 body, the stored row (`sqlite3` is not assumed installed; show it through a scratch program in an ignored folder, deleted afterwards), each refusal body, the concurrent sign up result, the 405 headers, the `goose_db_version` rows. Name the function that handles each What Breaks line for a server and a store, or why it does not apply. The commit hash.
