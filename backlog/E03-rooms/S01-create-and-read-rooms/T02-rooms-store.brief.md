# Brief: E03/S01/T02 Rooms store

## Must

1. A goose migration creates `rooms`: ID primary key, name, name key, capacity with a check of 1 to 500, opening hours as text, created at and deleted at as Unix seconds (deleted at nullable), and a partial unique index on name key over rows whose deleted at is null.
   Test: after `sqlite.Open`, insert two rooms with one name key and no deleted at directly with `Exec` (second fails); the same name key with the first row's deleted at set (succeeds); capacity 0 (fails).
   Missing: the duplicate insert succeeds.
2. `CreateRoom` then `RoomByID` returns the room with every field equal, created at to the second, and opening hours for every weekday equal, closed days included (absent from the map both ways).
   Test: a room open Monday 8 to 18 and Saturday 0 to 24, closed otherwise; compare.
   Missing: closed days come back as open 0 to 0.
3. The name key is `booking.RoomNameKey(name)`, so names differing only in letter case collide, Unicode letters included: `CreateRoom` for a second room whose name key equals an existing room's that is not deleted returns `booking.ErrRoomNameTaken`, decided by the unique index. Two concurrent creates with one name: exactly one succeeds.
   Test: `Meeting` then `MEETING`; `Ärger` then `ärger`; then two goroutines under a 10 s limit.
   Missing: `MEETING` is stored.
4. `Rooms` returns every room not deleted, ordered by name key, then ID; `RoomByID` for an unknown ID or a deleted room returns `booking.ErrRoomNotFound`.
   Test: three rooms inserted out of order and one marked deleted with `Exec`; observe the order and that the deleted one is absent and not found by ID.
5. A busy database makes `CreateRoom` return `booking.ErrStorageBusy`.
   Test: a second pool holding a write transaction past the busy timeout, under a 15 s limit, rolled back on every exit.
6. `booking.RoomNameKey(name string) string` returns the name lower cased with `strings.ToLower`; it is the one definition of "the same name ignoring case".
   Test: rows `Meeting` and `MEETING` equal, `Ärger` and `ärger` equal, `Room 1` and `Room 2` differ.
7. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./repositories/booking/... ./services/booking/...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Storage, Rooms) holds the rules.

Change map:
- Responsibility: `repositories/booking/` (new module, in `ARCHITECTURE.md`) owns SQL and row mapping for rooms. Files: `store.go` (`Store`, `New`, `storeError`, `rollbackUnlessCommitted`), `rooms.go`, `hours.go` (the stored representation of opening hours). `services/booking/room.go` gains `RoomNameKey`. `migrations/` gains the rooms migration.
- Dependency: `booking store -> booking, sqlite`. It never imports `repositories/accounts`.
- Boundary: opening hours become a JSON text of weekday number to open and close in this store, encoded with `encoding/json`, and back; rows become `booking.Room`.
- Seam: `bookingrepo.New(db)` on a temporary file from `sqlite.Open`; `RoomNameKey` by a table test in `services/booking`.
- Reuse: `booking.Store`, `booking.Room`, `booking.RoomID`, `booking.OpeningHours`, `booking.DayHours`, `booking.Hour`, `booking.ErrRoomNotFound`, `booking.ErrRoomNameTaken`, `booking.ErrStorageBusy` (`services/booking`); `sqlite.Open`, `sqlite.IsUniqueViolation`, `sqlite.IsBusy` (`infrastructure/sqlite`). The shape of `storeError` and `rollbackUnlessCommitted` matches `repositories/accounts/store.go`; write this store's own, mapping to booking errors, since a store never imports another store.

Function plan, in fill order:

```go
func RoomNameKey(name string) string

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store
func (s *Store) CreateRoom(ctx context.Context, room booking.Room) error
func (s *Store) Rooms(ctx context.Context) ([]booking.Room, error)
func (s *Store) RoomByID(ctx context.Context, id booking.RoomID) (booking.Room, error)

func encodeHours(hours booking.OpeningHours) (string, error)
func decodeHours(text string) (booking.OpeningHours, error)
func storeError(err error) error
```

- `storeError`: nil stays nil; unique violation to `booking.ErrRoomNameTaken`; busy to `booking.ErrStorageBusy`; anything else wrapped.
- `decodeHours` refuses a weekday number outside 0 to 6 or an hour outside 0 to 24 with an error, so a corrupt row is never read as valid.
- The directory `repositories/booking`, package `booking`, imported as `bookingrepo`. Add `var _ booking.Store = (*Store)(nil)`. Tests: positive and negative files for rooms and for the hours representation.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
