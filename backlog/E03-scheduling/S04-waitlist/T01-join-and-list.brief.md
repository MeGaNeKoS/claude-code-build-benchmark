# Brief: E03/S04/T01 Join the waitlist and list my entries

## Must

1. `POST /waitlist-entries` by a signed in caller with JSON `{"room_id": <int>, "slot_start": "<RFC 3339>"}` answers 201 with `{"id", "room_id", "slot_start", "slot_end", "status": "waiting", "joined_at"}`, times RFC 3339 in the system zone.
2. Body errors answer as on `POST /bookings`, through the same functions.
3. Checks, in this order, inside one transaction with the insert: `slot_not_on_hour`, `room_not_found`, `slot_started`, `slot_too_far_ahead`, `outside_opening_hours` (the same functions and codes as booking a seat); then the caller holds a confirmed booking at that slot start in any room: 409 `already_booked_this_hour`; then the slot has a free seat: 409 `slot_has_free_seats`; then the caller already has a `waiting` entry for that room and slot: 409 `already_waiting`, decided by a partial unique index.
4. A person may wait for several rooms at the same slot start.
5. `GET /me/waitlist-entries` answers 200 with `{"entries": [...]}`: the caller's `waiting` entries whose slot start is after the clock's time, ordered by slot start then id, each with the fields of Must 1 plus `room_name`, and no position. None gives `[]`.
6. A new reversible migration `migrations/00007_waitlist_entries.sql` creates `waitlist_entries(id INTEGER PRIMARY KEY, room_id INTEGER NOT NULL REFERENCES rooms(id), account_id INTEGER NOT NULL REFERENCES accounts(id), slot_start INTEGER NOT NULL, status TEXT NOT NULL CHECK (status IN ('waiting', 'promoted', 'skipped')), joined_at INTEGER NOT NULL)`, a unique index on `(room_id, slot_start, account_id)` where `status = 'waiting'`, and an index on `(room_id, slot_start, status, joined_at)`.
7. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...` pass. One signed commit holds the task.

## Context

You are `roombooking-implementer`, the only specialist; you own the whole repository and every commit. The lead owns `backlog/`: do not edit it. `ARCHITECTURE.md` "Waitlist" decisions bind this task. The next task promotes entries; this one only creates and lists them.

### Change map

- **Responsibility.** `services/scheduling/waitlist.go` (new): entry id, `WaitlistStatus` with its three values, `WaitlistEntry`, `NewWaitlistEntry`, `WaitlistEntryWithRoom`, the join rule. `services/scheduling/join_waitlist.go` (new): `Service.JoinWaitlist`, `Service.MyWaitlistEntries`. `services/scheduling/errors.go`: `ErrSlotHasFreeSeats`, `ErrAlreadyWaiting`. `services/scheduling/service.go`: `Tx` grows. `repositories/scheduling/waitlist.go` (new): entry queries and row mapping. `server/rest/waitlist.go` (new): the two routes and shapes. `server/rest/problem.go`, `server/rest/router.go`.
- **Dependency.** No new edge.
- **Boundary.** As for booking a seat; rows become `WaitlistEntry` in the store.
- **Seam.** `POST /waitlist-entries`, `GET /me/waitlist-entries`.
- **Reuse.** `Grid.ParseSlotStart`, `Grid.CheckBookableSlot`, `Tx.FindActiveRoom`, `Tx.SlotOccupancy`, `SlotOccupancy`, `BookRequest`, `Store.InTransaction`, `ErrAlreadyBookedThisHour` (`services/scheduling/`); `isUniqueViolation`, `settleTransaction` (`repositories/scheduling/store.go`); `bookRequestFrom`, `formatInstant`, `callerFrom`, `requireSignedIn`, `decodeJSONBody`, `writeJSON`, `WriteProblem` (`server/rest/`).

### Function plan

```go
// services/scheduling/join_waitlist.go
func (s *Service) JoinWaitlist(ctx context.Context, caller accountsservice.AccountID, request BookRequest) (WaitlistEntry, error) {
	slot, err := s.grid.ParseSlotStart(request.SlotStart)
	now := s.clock.Now()
	var entry WaitlistEntry
	err = s.store.InTransaction(ctx, func(tx Tx) error {
		room, err := tx.FindActiveRoom(ctx, request.RoomID)
		err = s.grid.CheckBookableSlot(room.Hours, slot, now)
		occupancy, err := tx.SlotOccupancy(ctx, room.ID, slot, caller)
		err = checkWaitlistJoinable(occupancy, room.Capacity)  // ErrAlreadyBookedThisHour, ErrSlotHasFreeSeats
		entry, err = tx.InsertWaitlistEntry(ctx, NewWaitlistEntry{RoomID: room.ID, AccountID: caller, SlotStart: slot, JoinedAt: now}) // ErrAlreadyWaiting
		return err
	})
	return entry, err
}

func (s *Service) MyWaitlistEntries(ctx context.Context, caller accountsservice.AccountID) ([]WaitlistEntryWithRoom, error) // waiting, slot start after now
```

```go
// services/scheduling/waitlist.go
type WaitlistEntryID int64
type WaitlistStatus string
const ( WaitlistWaiting WaitlistStatus = "waiting"; WaitlistPromoted WaitlistStatus = "promoted"; WaitlistSkipped WaitlistStatus = "skipped" )
type WaitlistEntry struct {
	ID        WaitlistEntryID
	RoomID    RoomID
	AccountID accountsservice.AccountID
	SlotStart SlotStart
	Status    WaitlistStatus
	JoinedAt  time.Time
}
type NewWaitlistEntry struct { RoomID RoomID; AccountID accountsservice.AccountID; SlotStart SlotStart; JoinedAt time.Time }
type WaitlistEntryWithRoom struct { Entry WaitlistEntry; RoomName RoomName }
func checkWaitlistJoinable(occupancy SlotOccupancy, capacity Capacity) error
```

```go
// services/scheduling/service.go, Tx gains:
InsertWaitlistEntry(ctx context.Context, entry NewWaitlistEntry) (WaitlistEntry, error)
WaitingEntriesOfAccount(ctx context.Context, account accountsservice.AccountID, slotStartAfter time.Time) ([]WaitlistEntryWithRoom, error)
```

```go
// server/rest/waitlist.go
type waitlistEntryResponse struct{ ID int64 `json:"id"`; RoomID int64 `json:"room_id"`; RoomName string `json:"room_name,omitempty"`; SlotStart string `json:"slot_start"`; SlotEnd string `json:"slot_end"`; Status string `json:"status"`; JoinedAt string `json:"joined_at"` }
func joinWaitlistHandler(service *schedulingservice.Service, location *time.Location) http.HandlerFunc
func myWaitlistEntriesHandler(service *schedulingservice.Service, location *time.Location) http.HandlerFunc
```

`toAppError` maps `ErrSlotHasFreeSeats` and `ErrAlreadyWaiting` to 409.

### Rules

From the user, this session: "Joining a waitlist is refused for a slot with free seats, and for an hour where they already hold a booking. A waitlist entry ends when the slot starts. People see their own entries, without a position." "Never run a docker command here." "Git: init on main, signed commits, no push." Lint with `bin/golangci-lint`, never `~/go/bin/golangci-lint`.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`." "A file over 1000 lines is full, tests included."

Write no tests: the user approved none. Work from the coder card of `meganeko-ai-workflows:coding-practices`; load `meganeko-ai-workflows:git-command` before the commit.

## Report

Answer each Must by number, with the requests you ran and what came back. For each What Breaks line under "A Server That Accepts Requests" and "A Store", name the function that handles it, or say why it does not apply.
