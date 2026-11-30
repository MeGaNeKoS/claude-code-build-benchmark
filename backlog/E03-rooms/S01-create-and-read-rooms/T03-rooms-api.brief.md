# Brief: E03/S01/T03 Rooms API

## Must

1. `POST /v1/rooms` by the admin with `{"name","capacity","opening_hours"}` answers 201 with the room: `{"id","name","capacity","opening_hours","created_at"}`. `opening_hours` always has the seven keys `monday` to `sunday`, each `{"open","close"}` or `null` for closed; in a request a key may be absent or `null`, both meaning closed.
   Test: `httptest` against `rest.NewHandler` wired with real accounts and booking services and stores on a temporary database; the admin created with `EnsureAdmin` and signed in; observe status and every field, `created_at` in RFC 3339 in the configured zone.
   Missing: 404, since the route does not exist.
2. A member calling `POST /v1/rooms` answers 403 `permission_required`; no token answers 401 `authorization_required`. Every admin route goes through one admin check placed after the token middleware.
   Test: a signed in member and an anonymous request; observe status and `code`; and the admin passing (Must 1).
   Missing: the member's request creates a room.
3. Service refusals map: `*booking.ValidationError` to 422 `validation_failed` with its fields, `booking.ErrRoomNameTaken` to 409 `room_name_taken`, `booking.ErrRoomNotFound` to 404 `room_not_found`, `booking.ErrStorageBusy` to 503 `storage_unavailable`.
   Test: over HTTP a name of 101 characters, capacity 0, Monday open 18 close 8 (observe the three fields), and a duplicate name (observe 409); `toAppError` rows for `ErrStorageBusy` in a package test.
4. An hour that is a JSON number but not a whole number, such as `8.5`, answers 422 `validation_failed` with field `opening_hours.<weekday>.open` or `.close` and code `invalid_hour`, without calling the service. An unknown weekday key, or a value of the wrong JSON type, answers 400 `request_invalid`.
   Test: rows `{"monday":{"open":8.5,"close":18}}`, `{"funday":null}`, `{"monday":{"open":"8","close":18}}`, `"capacity":2.5`; observe status, `code`, field.
   Missing: `8.5` is truncated to 8.
5. `GET /v1/rooms` by any signed in caller answers 200 `{"rooms":[...]}` in the store's order; `GET /v1/rooms/{id}` answers 200 with the room, or 404 `room_not_found`.
   Test: two rooms created by the admin, listed and read by a member; an unknown ID.
6. `cmd/server` builds the booking store and service (`time.Now`, `crypto/rand.Text` as `NewID`, the configured zone) and passes the service to `rest.NewHandler`. The binary tests still pass.
7. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Rooms, API routes, HTTP server) holds the rules.

Change map:
- Responsibility: `server/rest/` gains the room routes and shapes (new file `rooms.go`), the admin check (`auth.go`, `requireAdmin`), and the booking entries of `toAppError` (`problem.go`). `cmd/server/main.go` gains the booking wiring.
- Dependency: `rest -> booking` and `cmd -> booking, booking store`, as listed.
- Boundary: JSON numbers for hours become `booking.Hour` here, refusing non integers; `booking.Room` becomes the response shape here.
- Seam: `rest.NewHandler` through `httptest` with real services and stores; `toAppError` from a package test.
- Reuse: `apiHandler`, `decodeJSON`, `writeJSON`, `formatInstant`, `requireCaller`, `WriteProblem`, `toAppError`, `FieldError`, the shared test wiring (`server/rest`); `accounts.Caller`, `accounts.RoleAdmin`, `accounts.Service.EnsureAdmin`; `booking.Service` `CreateRoom`, `Rooms`, `Room`, `booking.RoomInput`, `booking.OpeningHours`, `booking.DayHours`, `booking.Hour`, `booking.RoomID`, `booking.NewService`, `booking.Deps`; `bookingrepo.New`; `encoding/json.Number` for hour values.

Function plan, in fill order:

```go
type Dependencies struct {
	Logger    *slog.Logger
	Readiness *Readiness
	Location  *time.Location
	Accounts  *accounts.Service
	Booking   *booking.Service
}

func registerRoomRoutes(mux *http.ServeMux, deps Dependencies) {
	signedIn := func(h http.Handler) http.Handler { return requireCaller(deps.Accounts, h) }
	admin := func(h http.Handler) http.Handler { return requireCaller(deps.Accounts, requireAdmin(h)) }
	mux.Handle("POST /v1/rooms", admin(createRoom(deps)))
	mux.Handle("GET /v1/rooms", signedIn(listRooms(deps)))
	mux.Handle("GET /v1/rooms/{id}", signedIn(getRoom(deps)))
}

func createRoom(deps Dependencies) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		var body roomRequest
		if err := decodeJSON(r, &body); err != nil {
			return err
		}
		input, err := toRoomInput(body)
		if err != nil {
			return err
		}
		room, err := deps.Booking.CreateRoom(r.Context(), input)
		if err != nil {
			return err
		}
		return writeJSON(w, http.StatusCreated, toRoomResponse(room, deps.Location))
	}
}
```

- `requireCaller` now puts the `accounts.Caller` that `Authenticate` returns on the request context, and `callerFrom(ctx context.Context) (accounts.Caller, bool)` reads it; both arrive in this task, with `requireAdmin` as their first reader.
- `requireAdmin(next http.Handler) http.Handler`: the caller from the context must have `accounts.RoleAdmin`, else 403 `permission_required`; no caller on the context is a 500, since the route was wired without `requireCaller`.
- `roomRequest` with `Name string`, `Capacity int`, `OpeningHours weekRequest`; `weekRequest` has seven named pointer fields so unknown keys are refused by `decodeJSON`; each day `{Open, Close json.Number}`.
- `toRoomInput(body roomRequest) (booking.RoomInput, error)`: adapt; `*AppError` 422 with every `invalid_hour` field per Must 4.
- `toRoomResponse(room booking.Room, location *time.Location) roomResponse`: adapt; all seven weekday keys.
- `listRooms`, `getRoom`: as `createRoom`; `getRoom` reads `r.PathValue("id")`.
- `NewHandler` calls `registerRoomRoutes(mux, deps)`.

How `encoding/json` treats a quoted string or a fraction for a `json.Number` field is yours to confirm by the Must 4 test.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Admins create and edit rooms through the API." "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
