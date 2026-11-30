# Brief: E02/S01/T03 Accounts API

## Must

1. `POST /v1/accounts` with `{"email","password"}` valid creates a member and answers 201 with `{"id","email","role","created_at"}`, `created_at` in RFC 3339 in the configured zone; no session is created.
   Test: `httptest` against `rest.NewHandler` wired with a real accounts service and store on a temporary database (`HashIterations` 1000, a settable clock); observe status and every field, then that a sign in is needed to get a token.
   Missing: 404 problem, since the route does not exist.
2. Sign up refusals: a taken email answers 409 `email_taken`; a bad email and a bad password length together answer one 422 `validation_failed` whose `errors` lists `{"field":"email","code":"invalid_email"}` and `{"field":"password","code":"password_length"}`, each with a `detail`; missing fields count as empty and give the same codes.
   Test: rows for each; observe status, `code`, and `errors`.
   Missing: a 500, since the product errors are not mapped.
3. A body that is not one JSON object of the expected fields answers 400 `request_invalid`: empty body, malformed JSON, a field of the wrong type, an unknown field, and data after the object. A body over 64 KiB sent without `Content-Length` answers 413 `payload_too_large`.
   Test: rows for each on `POST /v1/accounts`; the 413 row sends the body chunked.
   Missing: unknown fields or trailing data are accepted.
4. `POST /v1/sessions` with the right credentials answers 201 with `{"token"}`; the token then authenticates `DELETE /v1/sessions/current`.
   Test: sign up, sign in, sign out with that token; observe 201, then 204.
   Missing: 404.
5. Wrong password, unknown email, and malformed email at sign in answer 401 `invalid_credentials` with `WWW-Authenticate: Bearer`.
   Test: rows for each; observe identical status, code, and `detail`.
   Missing: the unknown email gets a different answer.
6. After 5 failed sign ins for one email, the next, with the right password, answers 429 `sign_in_locked` with a `Retry-After` header in whole seconds; after the clock moves past the window the right password answers 201.
   Test: through the settable clock; observe 429, `Retry-After` equal to the seconds left, then 201.
   Missing: the sixth attempt answers 201.
7. A route behind the token middleware answers 401: `authorization_required` with no `Authorization` header; `authorization_invalid` for a scheme other than `Bearer`, an empty token, an unknown token, an expired token, and a signed out token. The scheme name is matched ignoring case.
   Test: rows against `DELETE /v1/sessions/current`; observe status, `code`, `WWW-Authenticate`; and `bearer <token>` in lower case succeeding.
   Missing: requests without a token reach the handler.
8. `DELETE /v1/sessions/current` ends only the presenting token's session.
   Test: two sign ins for one account; sign out with the first; observe the first token gets 401 and the second gets 204 on its own sign out.
9. The accounts service's `ErrBusy` and `ErrStorageBusy` answer 503 `service_busy` and `storage_unavailable`.
   Test: inside the package, `toAppError` rows for each error; observe the category.
10. `cmd/server` builds the accounts store and service (`ProductionHashIterations`, one hash slot per CPU, the system clock, `crypto/rand.Reader`) and passes them and the configured zone to `rest.NewHandler`. The binary tests of T05 still pass.
11. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (HTTP server, Accounts, API routes) holds the rules. Skill files are on disk under `C:\Users\MeGaNeKo\.claude-kokage\plugins\cache\meganeko-workflows\meganeko-ai-workflows\3737eac1611d\plugins\meganeko-ai-workflows\skills\`; besides the coder card, read `api\references\problem-json\index.md`.

Change map:
- Responsibility: `server/rest/` gains JSON decoding and encoding, the account and session routes, the token middleware, and the accounts entries of `toAppError`. New files: `json.go` (`decodeJSON`, `writeJSON`, `formatInstant`), `accounts.go` (routes, handlers, request and response shapes), `auth.go` (`requireCaller`, `bearerToken`, `callerFrom`). `problem.go` gains `AppError.RetryAfter`, the new categories, and the mapping. `cmd/server/main.go` gains the wiring.
- Dependency: `rest -> accounts` and `cmd -> accounts, accounts store`, all listed in `ARCHITECTURE.md`. rest never imports a store except in tests.
- Boundary: JSON bodies and the `Authorization` header become service inputs here; `accounts` errors become problems only in `toAppError`.
- Seam: `rest.NewHandler` through `httptest` with real service and store on a temporary database; `toAppError` from a package test for Must 9.
- Reuse: `WriteProblem`, `toAppError`, `AppError`, `ProblemCode`, `FieldError`, `requestIDFrom`, the body limit middleware (`server/rest`); `accounts.Service` `SignUp`, `SignIn`, `SignOut`, `Authenticate`, `accounts.Caller`, `accounts.Token`, every error in `services/accounts/errors.go`, `accounts.ProductionHashIterations`; `accountsrepo.New` (`repositories/accounts`); `sqlite.Open`; `encoding/json.Decoder` with `DisallowUnknownFields`; `*http.MaxBytesError`.

Function plan, in fill order:

```go
type Dependencies struct {
	Logger    *slog.Logger
	Readiness *Readiness
	Location  *time.Location
	Accounts  *accounts.Service
}

type apiHandler func(w http.ResponseWriter, r *http.Request) error

func (h apiHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := h(w, r); err != nil {
		WriteProblem(w, requestIDFrom(r.Context()), toAppError(err))
	}
}

func registerAccountRoutes(mux *http.ServeMux, deps Dependencies) {
	mux.Handle("POST /v1/accounts", signUp(deps))
	mux.Handle("POST /v1/sessions", signIn(deps))
	mux.Handle("DELETE /v1/sessions/current", requireCaller(deps.Accounts, signOut(deps)))
}

func signUp(deps Dependencies) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		var body credentialsRequest
		if err := decodeJSON(r, &body); err != nil {
			return err
		}
		account, err := deps.Accounts.SignUp(r.Context(), body.Email, body.Password)
		if err != nil {
			return err
		}
		return writeJSON(w, http.StatusCreated, toAccountResponse(account, deps.Location))
	}
}
```

- `decodeJSON(r *http.Request, target any) error`: exactly one JSON object with known fields; returns `*AppError` `request_invalid` or `payload_too_large` per Must 3.
- `writeJSON(w http.ResponseWriter, status int, value any) error`: sets `Content-Type: application/json`, the status, and the body.
- `formatInstant(t time.Time, location *time.Location) string`: RFC 3339 in that zone.
- `signIn(deps Dependencies) apiHandler`, `signOut(deps Dependencies) apiHandler`: as `signUp`, answering 201 `{"token"}` and 204.
- `requireCaller(service *accounts.Service, next http.Handler) http.Handler`: `bearerToken`, then `Authenticate`, then the caller on the context; problems per Must 7.
- `bearerToken(r *http.Request) (accounts.Token, error)`: the token, or an `*AppError` `authorization_required` or `authorization_invalid`.
- `callerFrom(ctx context.Context) (accounts.Caller, bool)`.
- `toAppError` gains: `*accounts.ValidationError` to 422 `validation_failed` with field errors, `ErrEmailTaken` 409 `email_taken`, `ErrInvalidCredentials` 401 `invalid_credentials`, `*accounts.SignInLockedError` 429 `sign_in_locked` with `RetryAfter`, `ErrUnauthenticated` 401 `authorization_invalid`, `ErrBusy` 503 `service_busy`, `ErrStorageBusy` 503 `storage_unavailable`. `WriteProblem` sets `Retry-After` in whole seconds, rounded up, when `RetryAfter` is positive.
- `NewHandler` calls `registerAccountRoutes(mux, deps)` after the health routes.

The admin check is not part of this task; it arrives with the first admin route. Tests: one positive and one negative file per area (sign up, sessions, token middleware, JSON decoding); the shared test wiring lives in a test file.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
