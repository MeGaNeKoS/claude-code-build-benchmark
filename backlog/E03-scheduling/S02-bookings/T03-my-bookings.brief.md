# Brief: E03/S02/T03 My bookings

## Must

1. `GET /me/bookings` by a signed in account answers 200 with `{"bookings": [...]}`: the caller's confirmed bookings whose slot end is after now, ordered by slot start, then id. Each item has exactly the shape `POST /bookings` answers with (`id`, `room_id`, `room_name`, `slot_start`, `slot_end`, `status`, `created_at`, `cancelled_at`), times in RFC 3339 in the system zone. No bookings gives `"bookings": []`.
2. Another account's bookings never appear: shown with two accounts holding bookings in the same slot.
3. A booking whose slot is in progress (started, not ended) still appears; one whose slot has ended does not. Shown with a stand in clock in a scratch entry in the ignored `bin/scratch` folder, deleted afterwards.
4. A booking in a room that was later soft deleted still appears with that room's name.
5. No token is 401. `/me/bookings` answers 405 with `Allow: GET, HEAD` for other methods.
6. The bookings and their room names are read in one query; "now" comes from the service's clock, never from the store or SQL `now`.
7. One signed commit on `main` following the `meganeko-ai-workflows:git-command` skill, with no Co-Authored-By line. Do not push.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. Read `ARCHITECTURE.md`. No tests: the user asked for none.

Quoted from the user: "People book a room for a time slot, see what's booked in a room on a day, and can cancel or reschedule." "Only the owner cancels or reschedules, until the slot starts." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

### Change map

- **Responsibility.** `services/scheduling`: listing the caller's current bookings, the "not ended" rule. `repositories/scheduling`: the query. `server/rest`: the route and response.
- **Dependency.** No new edge.
- **Boundary.** Rows to `scheduling.Booking` in the store (use `StoredSlotStart`); `Booking` to the booking response in rest.
- **Seam.** `GET /me/bookings` on the running binary.
- **Reuse.** `Booking`, `SlotStart`, `StoredSlotStart`, `slotLength` (`services/scheduling`), `Service.now`, `Store` (`services/scheduling/service.go`), `closeRows` (`repositories/scheduling/rooms.go`), `toBookingResponse`, `bookingResponse` (`server/rest/bookings.go`), `authenticated`, `writeJSON`, `allowedMethods` (`server/rest`).

### Function plan

```go
// services/scheduling/service.go
// Store gains BookingsOfAccountStartingAfter(ctx, account accounts.AccountID, startsAfter time.Time) ([]Booking, error)
//   confirmed only, joined to rooms for the name, ordered by slot_start, id; slot_start > startsAfter
func (s *Service) MyBookings(ctx context.Context, caller accounts.Caller) ([]Booking, error)
//   return s.store.BookingsOfAccountStartingAfter(ctx, caller.AccountID, s.now().Add(-slotLength))

// repositories/scheduling/bookings.go
func (s *Store) BookingsOfAccountStartingAfter(ctx context.Context, account accounts.AccountID, startsAfter time.Time) ([]Booking, error)

// server/rest/bookings.go
type myBookingsResponse struct{ Bookings []bookingResponse }   // json "bookings", never null
func handleMyBookings(service *scheduling.Service, location *time.Location) callerHandler
```

The slot end rule (`slot_start + slotLength > now`) is computed in scheduling: the service passes the earliest slot start still listed (`now - slotLength`, exclusive), and the store compares against that value only.

A planned function that cannot work as written comes back to the lead unchanged, with the reason.

## Report

Each Must by number with the request and what came back: both accounts' bodies, the empty body, the scratch clock output for an in progress and an ended slot, the deleted room case, the 401 and the 405 header. The commit hash.
