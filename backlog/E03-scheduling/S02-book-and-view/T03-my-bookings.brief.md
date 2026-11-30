# Brief: E03/S02/T03 My bookings

## Must

1. `GET /me/bookings` by a signed in caller answers 200 with `{"bookings": [...]}`: the caller's confirmed bookings whose slot end is after the clock's time, ordered by slot start then id. Each is `{"id", "room_id", "room_name", "slot_start", "slot_end", "status", "created_at"}`, times RFC 3339 in the system zone.
2. Cancelled bookings, bookings whose slot has ended, and other people's bookings are absent. A booking whose slot has started but not ended is present. No bookings gives `"bookings": []`.
3. Without a valid token it answers 401 `unauthenticated`.
4. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...` pass. One signed commit holds the task.

## Context

You are `roombooking-implementer`, the only specialist; you own the whole repository and every commit. The lead owns `backlog/`: do not edit it. `ARCHITECTURE.md` "Bookings" decisions bind this task.

### Change map

- **Responsibility.** `services/scheduling/my_bookings.go` (new): `BookingWithRoom` and `Service.MyBookings`. `services/scheduling/slot.go`: the rule for the earliest slot start that has not ended. `services/scheduling/service.go`: `Tx` grows. `repositories/scheduling/bookings.go`: the query, joined with rooms for the name. `server/rest/my_bookings.go` (new): the route and its shapes. `server/rest/router.go`: the route.
- **Dependency.** No new edge.
- **Boundary.** Rows become `BookingWithRoom` in the store; JSON in rest with `formatInstant`.
- **Seam.** `GET /me/bookings`.
- **Reuse.** `Booking`, `BookingConfirmed`, `SlotStart`, `slotLength`, `RoomName`, `Store.InTransaction`, `Clock` (`services/scheduling/`); `bookingResponseFrom`, `formatInstant`, `callerFrom`, `requireSignedIn`, `writeJSON`, `WriteProblem` (`server/rest/`); the booking row mapping in `repositories/scheduling/bookings.go`.

### Function plan

```go
// services/scheduling/my_bookings.go
type BookingWithRoom struct {
	Booking  Booking
	RoomName RoomName
}

func (s *Service) MyBookings(ctx context.Context, caller accountsservice.AccountID) ([]BookingWithRoom, error) {
	after := earliestUnendedSlotStart(s.clock.Now()) // slot starts strictly after now minus one slot length
	var bookings []BookingWithRoom
	err := s.store.InTransaction(ctx, func(tx Tx) error {
		bookings, err = tx.ConfirmedBookingsOfAccount(ctx, caller, after)
		return err
	})
	return bookings, err
}
```

```go
// services/scheduling/slot.go
func earliestUnendedSlotStart(now time.Time) time.Time
// services/scheduling/service.go, Tx gains:
ConfirmedBookingsOfAccount(ctx context.Context, account accountsservice.AccountID, slotStartAfter time.Time) ([]BookingWithRoom, error)
```

```go
// server/rest/my_bookings.go
type myBookingResponse struct{ bookingResponse; RoomName string `json:"room_name"` } // or an equivalent flat struct with the Must 1 keys
type myBookingsResponse struct{ Bookings []myBookingResponse `json:"bookings"` }
func myBookingsHandler(service *schedulingservice.Service, location *time.Location) http.HandlerFunc
```

### Rules

From the user, this session: "They see it in their bookings." "Never run a docker command here." "Git: init on main, signed commits, no push." Lint with `bin/golangci-lint`, never `~/go/bin/golangci-lint`.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`." "A file over 1000 lines is full, tests included."

Write no tests: the user approved none. Work from the coder card of `meganeko-ai-workflows:coding-practices`; load `meganeko-ai-workflows:git-command` before the commit.

## Report

Answer each Must by number, with the requests you ran and what came back (moving stored instants in the scratch database is an acceptable way to make a slot started or ended). For each What Breaks line under "A Server That Accepts Requests" and "A Store", name the function that handles it, or say why it does not apply.
