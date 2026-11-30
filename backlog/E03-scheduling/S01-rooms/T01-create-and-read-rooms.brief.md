# Brief: E03/S01/T01 Create and read rooms

## Must

1. Migration `00004_rooms.sql` creates `rooms(id INTEGER PRIMARY KEY, name TEXT NOT NULL, name_key TEXT NOT NULL, capacity INTEGER NOT NULL CHECK (capacity BETWEEN 1 AND 500), state TEXT NOT NULL CHECK (state IN ('active','deleted')), created_at INTEGER NOT NULL)` with a unique index on `name_key` where `state = 'active'`, and `room_opening_hours(room_id INTEGER NOT NULL REFERENCES rooms(id), weekday INTEGER NOT NULL CHECK (weekday BETWEEN 0 AND 6), open_hour INTEGER NOT NULL, close_hour INTEGER NOT NULL, PRIMARY KEY (room_id, weekday))`; its down step drops all of them. `weekday` uses Go's `time.Weekday` numbering (Sunday 0). `name_key` is the name lowercased with `strings.ToLower`.
2. `POST /rooms` by the admin with `{"name": "...", "capacity": n, "opening_hours": {"monday": {"open": 8, "close": 18}, ...}}` answers 201 with the room: `{"id", "name", "capacity", "opening_hours"}`, where `opening_hours` always holds all seven weekday keys, `monday` to `sunday`, each `{"open","close"}` or `null` when closed. A weekday missing from the request, or given as `null`, is closed.
3. The room row and its hours rows are written in one transaction: a failure leaves neither.
4. `POST /rooms` by a signed in account that is not the admin answers 403 `forbidden`; without a valid token 401 `unauthenticated`.
5. Refused 400 `invalid_field`, with one `errors` entry per bad field: a name that is empty after trimming surrounding white space, or longer than 100 code points (field `name`); a capacity outside 1 to 500 (field `capacity`); an `opening_hours` key that is not a lowercase weekday name, whether its value is an object or `null` (field `opening_hours.<key>`, or field `opening_hours` when the key is longer than 9 characters, so caller text stays bounded); an hour outside 0 to 24, or `open >= close` (field `opening_hours.<weekday>`). A missing `name` or `capacity`, a missing `open` or `close` inside a given weekday, a non integer number, or an unknown field is 400 `invalid_request`. The stored name is the trimmed name. A body that fails these checks answers 400 even from a non admin; a well formed body from a non admin answers 403.
6. A name equal, after trimming and ignoring case, to a room whose state is `active` answers 409 `room_name_taken`. The unique index decides it: with two concurrent creates of one name, exactly one gets 201.
7. `GET /rooms` by anyone signed in answers 200 with `{"rooms": [...]}`, every active room ordered by `name_key`, each in the shape of Must 2. `GET /rooms/{id}` answers the room; an id that is unknown, not a positive integer, or names a deleted room answers 404 `room_not_found`. Both answer 401 without a valid token. The deleted case is shown by setting a room's `state` to `deleted` through a scratch program in an ignored folder (deleted afterwards), then `GET /rooms/{id}` gives 404 and `GET /rooms` omits it.
8. `GET /rooms` answers 405 for `PUT`, with `Allow` listing the methods served; `/rooms/{id}` with an id answers 405 for `POST` with an `Allow` header. The 404 and 405 answers of every existing route still hold.
9. The rule "only the admin creates a room" lives in `services/scheduling`, which receives the authenticated `accounts.Caller` as a parameter.
10. `go build ./...`, `go vet ./...`, `bin/golangci-lint.exe run ./...` pass; one signed commit on `main` following the `meganeko-ai-workflows:git-command` skill. Do not push.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. Read `ARCHITECTURE.md` (Defaults: Rooms, Errors, Storage, Concurrency). No tests: the user asked for none.

Quoted from the user: "Rooms have a capacity and opening hours." "Admins create and edit rooms through the API." "Opening hours per weekday, on the hour, inside one day." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

### Change map

- **Responsibility.** `services/scheduling` (new package, listed in `ARCHITECTURE.md`): room types, name, capacity and opening hours rules, the admin rule, create, list, get. `repositories/scheduling` (new package, listed): room and hours rows, the create transaction. `migrations`: the two tables. `server/rest`: the three routes, the weekday name conversion, three problem codes and the scheduling input error mapping. `app`: wiring.
- **Dependency.** scheduling -> accounts (for `accounts.Caller`); scheduling store -> scheduling; rest -> scheduling; app -> scheduling, scheduling store. All are in `ARCHITECTURE.md`. The scheduling store never imports the accounts store.
- **Boundary.** The body to `scheduling.RoomInput` (weekday keys still as strings) in rest; `RoomInput` to `RoomName`, `Capacity`, `OpeningHours`, including weekday names to `time.Weekday`, in scheduling; rows to `scheduling.Room` in the store; the path id to `scheduling.RoomID` in rest.
- **Seam.** `POST /rooms`, `GET /rooms`, `GET /rooms/{id}` on the running binary.
- **Reuse.** `authenticated`, `callerHandler` (`server/rest/auth.go`), `decodeJSON`, `writeJSON` (`server/rest/json.go`), `WriteProblem`, `NewAppError`, `toAppError`, `invalidInputAppError` (`server/rest/problems.go`), `allowedMethods`, `Dependencies`, `NewHandler` (`server/rest/routes.go`), `accounts.Caller` with `IsAdmin` (`services/accounts/session.go`), `app.Build` and `newAccountsService` as the wiring pattern (`app/app.go`), the accounts store's `ON CONFLICT ... DO NOTHING RETURNING` pattern (`repositories/accounts/store.go`). Library: `database/sql` transactions (`BeginTx` takes the write lock at begin), `unicode/utf8.RuneCountInString`, `strings.TrimSpace`, `strings.ToLower`, `strconv.ParseInt` for the path id, `http.Request.PathValue`.

### Function plan

`services/scheduling/`

```go
// room.go
type RoomID int64
type RoomName string        // trimmed, 1 to 100 code points; only parseRoomName makes one
type Capacity int           // 1 to 500
type HourRange struct{ Open, Close int }        // 0 <= Open < Close <= 24
type OpeningHours map[time.Weekday]HourRange     // a missing weekday is closed
type Room struct {
	ID       RoomID
	Name     RoomName
	Capacity Capacity
	Hours    OpeningHours
}
type RoomInput struct {
	Name     string
	Capacity int
	Hours    map[string]*HourRange  // keys as sent, nil value for null; parsed by parseOpeningHours
}
type NewRoom struct {
	Name      RoomName
	NameKey   string
	Capacity  Capacity
	Hours     OpeningHours
	CreatedAt time.Time
}

func parseRoom(input RoomInput) (RoomName, Capacity, OpeningHours, error)  // collects every FieldProblem
func parseRoomName(raw string) (RoomName, error)
func parseCapacity(raw int) (Capacity, error)
func parseOpeningHours(raw map[string]*HourRange) (OpeningHours, error)  // unknown key or bad range: field "opening_hours.<key>"

// weekday.go: the weekday name table, written once
func parseWeekday(name string) (time.Weekday, bool)   // "monday" to "sunday"
func WeekdayName(day time.Weekday) string             // the reverse, for rest's responses
func roomNameKey(name RoomName) string

// errors.go
var ErrForbidden = errors.New("forbidden")
var ErrRoomNotFound = errors.New("room not found")
var ErrRoomNameTaken = errors.New("room name taken")
type FieldProblem struct{ Field, Reason string }
type InvalidInputError struct{ Problems []FieldProblem }

// service.go
type Store interface {
	CreateRoom(ctx context.Context, room NewRoom) (Room, error)   // ErrRoomNameTaken
	ListRooms(ctx context.Context) ([]Room, error)                  // active, by name_key
	FindRoom(ctx context.Context, id RoomID) (Room, error)          // ErrRoomNotFound for missing or deleted
}
type ServiceConfig struct {
	Store Store
	Now   func() time.Time
}
type Service struct{ /* store, now */ }   // the system location arrives with the first task that reads it
func NewService(config ServiceConfig) *Service

func requireAdmin(caller accounts.Caller) error      // ErrForbidden unless caller.IsAdmin

func (s *Service) CreateRoom(ctx context.Context, caller accounts.Caller, input RoomInput) (Room, error)
//   requireAdmin(caller); name, capacity, hours, err := parseRoom(input)
//   return s.store.CreateRoom(ctx, NewRoom{name, roomNameKey(name), capacity, hours, s.now()})
func (s *Service) ListRooms(ctx context.Context) ([]Room, error)
func (s *Service) GetRoom(ctx context.Context, id RoomID) (Room, error)
```

`repositories/scheduling/rooms.go`: `type Store struct{ db *sql.DB }`, `NewStore(db)`, the three methods. `CreateRoom` inserts the room with `ON CONFLICT DO NOTHING RETURNING id` (no row back means `ErrRoomNameTaken`) and the hours rows in one transaction.

`server/rest/rooms.go`

```go
type roomRequest struct {
	Name         *string                       `json:"name"`
	Capacity     *int                          `json:"capacity"`
	OpeningHours map[string]*hourRangeRequest  `json:"opening_hours"`
}
type hourRangeRequest struct{ Open, Close *int }                 // json "open", "close"
type roomResponse struct{ ID int64; Name string; Capacity int; OpeningHours map[string]*hourRangeResponse }
type hourRangeResponse struct{ Open, Close int }

func toRoomInput(request roomRequest) (scheduling.RoomInput, error)   // *AppError invalid_request for missing fields only; keys pass through
func toRoomResponse(room scheduling.Room) roomResponse               // all seven keys, named by scheduling.WeekdayName
func parseRoomID(raw string) (scheduling.RoomID, error)              // not a positive integer -> scheduling.ErrRoomNotFound
func handleCreateRoom(service *scheduling.Service) callerHandler
func handleListRooms(service *scheduling.Service) callerHandler
func handleGetRoom(service *scheduling.Service) callerHandler
```

The weekday name table is written once, in `services/scheduling/weekday.go`; rest calls it. `problems.go` gains `Forbidden` (403), `RoomNotFound` (404), `RoomNameTaken` (409), and `toAppError` maps the three scheduling errors and `*scheduling.InvalidInputError` through the same field error conversion as accounts. `Dependencies` gains `Scheduling *scheduling.Service`. `allowedMethods` answers for `/rooms` and for `/rooms/{id}` with any id segment.

`app.Build` builds `schedulingstore.NewStore(db)` and `scheduling.NewService(scheduling.ServiceConfig{Store, Now: time.Now})`, imported under aliases naming the layer.

A planned function that cannot work as written comes back to the lead unchanged, with the reason.

## Report

Each Must by number with the request and what came back: the 201 body, the rows, each refusal body, the 403 and 401, the concurrent create result, the list and get bodies, the 405 headers. Name the function that handles each What Breaks line for a server and a store, or why it does not apply. The commit hash.
