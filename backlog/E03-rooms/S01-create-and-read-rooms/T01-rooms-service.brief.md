# Brief: E03/S01/T01 Rooms service

## Must

1. `booking.Service.CreateRoom(ctx, input)` with a valid input stores and returns a `Room` with an ID from `Deps.NewID`, the name trimmed of surrounding spaces, the capacity, the opening hours, and created at from `Deps.Now`.
   Test: fake store, counting ID source, fixed clock; observe the returned and the stored room match, all fields.
   Missing: the placeholder panics.
2. The name, after trimming, must be 1 to 100 Unicode code points: field `name`, code `name_length`.
   Test: rows `""`, `"   "`, 100 code points of a multibyte letter (accepted), 101 code points; observe accept or the field.
3. The capacity must be 1 to 500: field `capacity`, code `capacity_range`.
   Test: rows 0, 1, 500, 501, -1.
4. For each weekday present in the opening hours, 0 ≤ open < close ≤ 24: field `opening_hours.<weekday in lower case English>`, code `invalid_hours`. An absent weekday is closed; all seven absent is valid.
   Test: rows open 8 close 18 (accepted), 0 and 24 (accepted), 18 and 8, 8 and 8, -1 and 5, 5 and 25, and no weekday at all (accepted); observe accept or the field `opening_hours.monday`.
5. Every failing field of one input is reported together in one `*booking.ValidationError`, in the order name, capacity, then weekdays Monday to Sunday, and the store is not called.
   Test: an input failing name, capacity, and two weekdays; observe the four fields in order and no store call.
6. A name the store reports taken returns `booking.ErrRoomNameTaken`.
   Test: fake store returning it; observe it with `errors.Is`.
7. `Rooms(ctx)` returns the store's rooms in its order; `Room(ctx, id)` returns one, and `booking.ErrRoomNotFound` passes through from the store.
   Test: fake store with two rooms; observe both; an unknown ID; observe the error.
8. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./services/booking/...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Rooms) holds the rules. Skill files are on disk under `C:\Users\MeGaNeKo\.claude-kokage\plugins\cache\meganeko-workflows\meganeko-ai-workflows\3737eac1611d\plugins\meganeko-ai-workflows\skills\`.

Change map:
- Responsibility: `services/booking/` (new module, listed in `ARCHITECTURE.md`) starts with rooms. Files: `room.go` (`RoomID`, `Room`, `RoomInput`, `checkRoom`), `hours.go` (`Hour`, `DayHours`, `OpeningHours`, `checkOpeningHours`), `service.go` (`Deps`, `Service`, `NewService`, room operations), `store.go` (`Store`), `errors.go`. The hour grid is not part of this task.
- Dependency: booking imports nothing in the project in this task (`booking -> accounts` arrives in E04).
- Boundary: whole hours arrive already as `Hour` values; rest converts JSON numbers and refuses non integers in its task.
- Seam: `booking.Service` with a hand written fake `Store` in a test file.
- Reuse: `unicode/utf8.RuneCountInString`, `strings.TrimSpace`, `time.Weekday`. Nothing in `services/booking` exists yet. `services/accounts` has its own `ValidationError`; booking declares its own, as each context owns its errors.

Function plan, in fill order:

```go
type Deps struct {
	Store    Store
	Now      func() time.Time
	NewID    func() string
	Location *time.Location
}

func NewService(deps Deps) *Service

func (s *Service) CreateRoom(ctx context.Context, input RoomInput) (Room, error) {
	checked, err := checkRoom(input)
	if err != nil {
		return Room{}, err
	}
	room := s.newRoom(checked)
	if err := s.store.CreateRoom(ctx, room); err != nil {
		return Room{}, err
	}
	return room, nil
}

func (s *Service) Rooms(ctx context.Context) ([]Room, error)
func (s *Service) Room(ctx context.Context, id RoomID) (Room, error)

type Store interface {
	CreateRoom(ctx context.Context, room Room) error
	Rooms(ctx context.Context) ([]Room, error)
	RoomByID(ctx context.Context, id RoomID) (Room, error)
}
```

- `type OpeningHours map[time.Weekday]DayHours`, `type DayHours struct { Open, Close Hour }`, `type Hour int`.
- `type RoomInput struct { Name string; Capacity int; Hours OpeningHours }`; `type Room struct { ID RoomID; Name string; Capacity int; Hours OpeningHours; CreatedAt time.Time }`.
- `checkRoom(input RoomInput) (RoomInput, error)`: compute; the trimmed input, or `*ValidationError` per Musts 2 to 5.
- `checkOpeningHours(hours OpeningHours) []FieldProblem`: compute; Must 4, weekdays Monday to Sunday.
- `newRoom(input RoomInput) Room`: ID and created at from `Deps`.
- Errors: `ErrRoomNotFound`, `ErrRoomNameTaken`, `ErrStorageBusy`, `*ValidationError{Fields []FieldProblem}` with `FieldProblem{Field, Code string}`.

`Deps.Location` is held for the grid in E04 and unused here; keep the field. The bounds are named constants beside their rules. Tests: positive and negative files for room rules and for room operations.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
