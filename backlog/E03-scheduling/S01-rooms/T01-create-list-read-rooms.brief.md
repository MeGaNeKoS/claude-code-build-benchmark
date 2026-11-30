# Brief: E03/S01/T01 Create, list, and read rooms

## Must

1. `POST /rooms` by the admin with JSON `{"name": "...", "capacity": <int>, "hours": {"monday": {"open": 8, "close": 18}, ...}}` answers 201 with the room: `{"id", "name", "capacity", "hours"}`, where `hours` lists only open days, keyed by lowercase English weekday name.
2. The name is trimmed of surrounding whitespace; empty after trimming, or over 100 Unicode code points, is refused 422 `invalid_room_name`. A name equal, ignoring ASCII case, to a room that is not deleted is refused 409 `room_name_taken`, decided by a partial unique index, never by a lookup before the insert.
3. A capacity outside 1 to 1000 is refused 422 `invalid_capacity`.
4. An unknown weekday key, an hour outside 0 to 24, or an opening hour not before its closing hour is refused 422 `invalid_opening_hours`, with a detail naming the weekday. A missing weekday is closed; an empty `hours` object is a room closed every day, which is allowed.
5. A missing `name`, `capacity`, or `hours`, an unknown field, or malformed JSON answers 400 `request_invalid` as on `POST /accounts`, through the same functions.
6. `GET /rooms` lists every room not deleted, ordered by name ignoring ASCII case, as `{"rooms": [...]}`. `GET /rooms/{room_id}` returns one. An id that is not a positive integer, or names no room or a deleted one, answers 404 `room_not_found`.
7. All three routes need a signed in caller (401 `unauthenticated` otherwise). `POST /rooms` by a caller whose role is not admin answers 403 `admin_only`. The admin check is one middleware every later admin route reuses.
8. The room and its hours are written in one transaction; if any part fails, nothing of the room remains.
9. A new reversible migration `migrations/00005_rooms.sql` creates `rooms(id INTEGER PRIMARY KEY, name TEXT NOT NULL, capacity INTEGER NOT NULL CHECK (capacity BETWEEN 1 AND 1000), status TEXT NOT NULL CHECK (status IN ('active', 'deleted')), created_at INTEGER NOT NULL, deleted_at INTEGER)`, a unique index on `name COLLATE NOCASE` where `status = 'active'`, and `room_hours(room_id INTEGER NOT NULL REFERENCES rooms(id), weekday INTEGER NOT NULL CHECK (weekday BETWEEN 0 AND 6), open_hour INTEGER NOT NULL, close_hour INTEGER NOT NULL, PRIMARY KEY (room_id, weekday), CHECK (0 <= open_hour AND open_hour < close_hour AND close_hour <= 24))`. Weekday numbers are Go's `time.Weekday` (Sunday 0).
10. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...` pass. One signed commit holds the task.

## Context

You are `roombooking-implementer`, the only specialist; you own the whole repository and every commit. The lead owns `backlog/`: do not edit it. `ARCHITECTURE.md` Rooms and Errors decisions bind this task. This task starts the `scheduling` context, which later tasks grow with bookings, the slot grid, and the waitlist.

### Change map

- **Responsibility.** `services/scheduling/` (new): `room.go` (room id, name, capacity, opening hours, room status, the room rules and `NewRoomSpec`), `errors.go` (product errors), `service.go` (the store and transaction ports, the clock port, `Service`, `CreateRoom`, `ListRooms`, `GetRoom`). `repositories/scheduling/store.go` (new): the transaction, room queries, row mapping, a unique violation becoming `ErrRoomNameTaken`. `server/rest/rooms.go` (new): the three routes and their request and response shapes. `server/rest/auth.go`: `requireSignedIn` now also puts the account in the context; `callerFrom`; `requireAdmin`. `server/rest/problem.go`: the new codes and mappings. `app/app.go`: wiring.
- **Dependency.** rest -> scheduling (allowed). scheduling store -> scheduling. app -> scheduling, scheduling store. scheduling does not import accounts in this task. The scheduling store never imports the accounts store.
- **Boundary.** Request JSON becomes `scheduling.RoomSpecRequest` in rest; weekday names and hour values become domain values only in `scheduling.NewRoomSpec`. Rows become `scheduling.Room` in the store. Product errors become problems only in `toAppError`.
- **Seam.** `POST /rooms`, `GET /rooms`, `GET /rooms/{room_id}`.
- **Reuse.** `decodeJSONBody`, `writeJSON`, `missingFieldError`, `WriteProblem`, `NewAppError`, `toAppError`, `newProblemCode`, `requireSignedIn`, `signedInTokenKey` (`server/rest/`); `accountsservice.Account`, `accountsservice.RoleAdmin` (`services/accounts/account.go`); the rollback pattern of `settleSignInAttempt` and the unique violation check of `isUniqueViolation` (`repositories/accounts/store.go`: reuse the approach, do not import that package; the scheduling store owns its own copy of the check because a store never imports another store). Library: `unicode/utf8`, `strings.TrimSpace`, `strconv.ParseInt`, `http.Request.PathValue`, `time.Weekday`.

### Function plan

```go
// services/scheduling/service.go
type Clock interface{ Now() time.Time }

// Store runs fn in one transaction: commit when fn returns nil, roll back otherwise.
type Store interface {
	InTransaction(ctx context.Context, fn func(tx Tx) error) error
}

type Tx interface {
	InsertRoom(ctx context.Context, spec RoomSpec, createdAt time.Time) (Room, error) // ErrRoomNameTaken
	ListActiveRooms(ctx context.Context) ([]Room, error)
	FindActiveRoom(ctx context.Context, id RoomID) (Room, error)                     // ErrRoomNotFound
}

type Service struct {
	store Store
	clock Clock
}
func NewService(store Store, clock Clock) *Service

func (s *Service) CreateRoom(ctx context.Context, request RoomSpecRequest) (Room, error) {
	spec, err := NewRoomSpec(request) // ErrInvalidRoomName, ErrInvalidCapacity, *InvalidOpeningHoursError
	var room Room
	err = s.store.InTransaction(ctx, func(tx Tx) error {
		room, err = tx.InsertRoom(ctx, spec, s.clock.Now())
		return err
	})
	return room, err
}
func (s *Service) ListRooms(ctx context.Context) ([]Room, error)
func (s *Service) GetRoom(ctx context.Context, id RoomID) (Room, error)
```

```go
// services/scheduling/room.go
const ( maxRoomNameRunes = 100; minCapacity = 1; maxCapacity = 1000; firstHour = 0; lastHour = 24 )

type RoomID int64
type RoomName string
type Capacity int
type HourRange struct{ Open, Close int }
type OpeningHours map[time.Weekday]HourRange // a missing weekday is closed
type RoomStatus string
const ( RoomActive RoomStatus = "active"; RoomDeleted RoomStatus = "deleted" )

type Room struct {
	ID       RoomID
	Name     RoomName
	Capacity Capacity
	Hours    OpeningHours
	Status   RoomStatus
}

type RoomSpecRequest struct {
	Name     string
	Capacity int
	Hours    map[string]HourRange // keyed by lowercase weekday name
}
type RoomSpec struct {
	Name     RoomName
	Capacity Capacity
	Hours    OpeningHours
}

func NewRoomSpec(request RoomSpecRequest) (RoomSpec, error) {
	name, err := parseRoomName(request.Name)
	capacity, err := parseCapacity(request.Capacity)
	hours, err := parseOpeningHours(request.Hours)
	return RoomSpec{Name: name, Capacity: capacity, Hours: hours}, nil
}
func parseRoomName(raw string) (RoomName, error)
func parseCapacity(raw int) (Capacity, error)
func parseOpeningHours(raw map[string]HourRange) (OpeningHours, error)
func parseWeekday(name string) (time.Weekday, error)
func WeekdayName(day time.Weekday) string // lowercase English, used by rest for the response keys
```

```go
// services/scheduling/errors.go
var ( ErrInvalidRoomName, ErrInvalidCapacity, ErrRoomNameTaken, ErrRoomNotFound = ... )
type InvalidOpeningHoursError struct{ Weekday, Reason string } // Weekday is the key as sent
```

```go
// repositories/scheduling/store.go
type Store struct{ db *sql.DB }
func NewStore(db *sql.DB) *Store
func (s *Store) InTransaction(ctx context.Context, fn func(tx schedulingservice.Tx) error) error // rollback registered once with defer
type transaction struct{ tx *sql.Tx }
func (t *transaction) InsertRoom(ctx context.Context, spec schedulingservice.RoomSpec, createdAt time.Time) (schedulingservice.Room, error)
func (t *transaction) ListActiveRooms(ctx context.Context) ([]schedulingservice.Room, error)
func (t *transaction) FindActiveRoom(ctx context.Context, id schedulingservice.RoomID) (schedulingservice.Room, error)
func loadOpeningHours(ctx context.Context, tx *sql.Tx, roomIDs []schedulingservice.RoomID) (map[schedulingservice.RoomID]schedulingservice.OpeningHours, error)
```

```go
// server/rest/auth.go
// requireSignedIn also stores the account; callerFrom reads it.
func callerFrom(ctx context.Context) accountsservice.Account
// requireAdmin answers 403 admin_only through WriteProblem when callerFrom is not RoleAdmin. It runs inside requireSignedIn.
func requireAdmin(next http.Handler) http.Handler

// server/rest/rooms.go
type hourRangeBody struct{ Open *int `json:"open"`; Close *int `json:"close"` } // missing open or close -> request_invalid naming hours.<day>.open
type roomSpecBody struct{ Name *string `json:"name"`; Capacity *int `json:"capacity"`; Hours map[string]hourRangeBody `json:"hours"` }
type roomResponse struct{ ID int64 `json:"id"`; Name string `json:"name"`; Capacity int `json:"capacity"`; Hours map[string]hourRangeResponse `json:"hours"` }
func createRoomHandler(service *schedulingservice.Service) http.HandlerFunc
func listRoomsHandler(service *schedulingservice.Service) http.HandlerFunc
func getRoomHandler(service *schedulingservice.Service) http.HandlerFunc
func roomIDFromPath(r *http.Request) (schedulingservice.RoomID, error) // not a positive integer -> ErrRoomNotFound
func roomResponseFrom(room schedulingservice.Room) roomResponse
```

`hours` absent (nil map after decode) is the missing field case; `{}` is a room closed all week. `toAppError` maps `ErrInvalidRoomName` and `ErrInvalidCapacity` to 422, `*InvalidOpeningHoursError` (errors.As) to 422 `invalid_opening_hours` with its weekday in the detail, `ErrRoomNameTaken` to 409, `ErrRoomNotFound` to 404 `room_not_found`. Add `admin_only` (403). `rest.Dependencies` gains `Scheduling *schedulingservice.Service`.

### Rules

From the user, this session: "Admins create and edit rooms through the API." "Never run a docker command here." "Git: init on main, signed commits, no push." Lint with `bin/golangci-lint`, never `~/go/bin/golangci-lint`.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`." "A file over 1000 lines is full, tests included."

Write no tests: the user approved none. Work from the coder card of `meganeko-ai-workflows:coding-practices`; load `meganeko-ai-workflows:git-command` before the commit.

## Report

Answer each Must by number, with the requests you ran and what came back. For each What Breaks line under "A Server That Accepts Requests", "A Store", and "A Duty Owed On Every Exit", name the function that handles it, or say why it does not apply.
