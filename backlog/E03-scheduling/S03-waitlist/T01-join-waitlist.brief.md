# Brief: E03/S03/T01 Join a waitlist and see my entries

## Must

1. Migration `00006_waitlist.sql` creates `waitlist_entries(id INTEGER PRIMARY KEY, room_id INTEGER NOT NULL REFERENCES rooms(id), account_id INTEGER NOT NULL REFERENCES accounts(id), slot_start INTEGER NOT NULL, status TEXT NOT NULL CHECK (status IN ('waiting','promoted','skipped','expired')), created_at INTEGER NOT NULL, ended_at INTEGER, CHECK ((status = 'waiting') = (ended_at IS NULL)))`, an index on `(room_id, slot_start, status, created_at, id)`, and a unique index on `(account_id, room_id, slot_start)` where `status = 'waiting'`; its down step drops them. Times are UTC unix seconds.
2. `POST /waitlist` with `{"room_id": n, "slot_start": "<RFC 3339>"}` by a signed in account, for a full slot, answers 201 with `{"id", "room_id", "room_name", "slot_start", "slot_end", "status": "waiting", "created_at"}`, times in RFC 3339 in the system zone. The body has no position field.
3. Body errors are those of `POST /bookings`: `slot_start` not RFC 3339 is 400 `invalid_field` with field `slot_start`; a missing field, a non integer `room_id`, or an unknown field is 400 `invalid_request`.
4. Refusals, in this order: off the local hour grid 422 `slot_not_on_grid`; at or before now 422 `slot_started`; beyond the 30 day horizon 422 `slot_beyond_horizon`; then in one write transaction: room unknown, deleted, or non positive 404 `room_not_found`; outside the weekday's opening hours 422 `outside_opening_hours`; the caller holds a confirmed booking at that slot start in any room 409 `already_booked_that_hour`; the caller already has a waiting entry for that room and slot 409 `already_waiting`; the slot has a free seat 409 `seats_available`. The unique index is a backstop: if the insert still meets it, the answer is `already_waiting`.
5. Waiting for the same hour in two different full rooms is allowed.
6. `GET /me/waitlist` answers 200 with `{"entries": [...]}`: the caller's entries with status `waiting` whose slot start is after now, ordered by slot start, then id, each in the shape of Must 2, never another account's. None gives `"entries": []`. Shown with two accounts waiting in the same slot.
7. No token is 401 on both routes. `/waitlist` answers 405 with `Allow: POST` and `/me/waitlist` with `Allow: GET, HEAD` for other methods.
8. The opening hours and own hour checks are the functions booking uses (`checkOpeningHours`, `checkAccountFreeAt`); the seat count comes from the same `CountConfirmed` and `hasFreeSeat`. `POST /bookings` answers as before (one 201 and one `slot_full` shown).
9. One signed commit on `main` following the `meganeko-ai-workflows:git-command` skill, with no Co-Authored-By line. Do not push.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. Read `ARCHITECTURE.md` (Defaults: Waitlist, Concurrency, Errors). No tests: the user asked for none. Promotion (T02) and expiry by housekeeping (T03) are later tasks; this task only adds entries and lists them.

Quoted from the user: "Joining a waitlist is refused for a slot with free seats, and for an hour where they already hold a booking. A waitlist entry ends when the slot starts. People see their own entries, without a position. No notifications." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

### Change map

- **Responsibility.** `services/scheduling`: the waitlist entry type and its states, the join rules, my waitlist. Put the waitlist service methods in a new `services/scheduling/waitlist.go` (one responsibility: the waitlist). `repositories/scheduling/waitlist.go` (new): the waitlist queries. `migrations`: the table. `server/rest/waitlist.go` (new): the two routes and the entry response; two problem codes in `problems.go`.
- **Dependency.** No new edge.
- **Boundary.** JSON to `BookingInput` in rest (reuse `toBookingInput`); rows to `WaitlistEntry` in the store (`StoredSlotStart`).
- **Seam.** `POST /waitlist` and `GET /me/waitlist` on the running binary.
- **Reuse.** `parseSlotStart`, `checkSlotTiming`, `hasFreeSeat` (`services/scheduling/slot.go`), `checkOpeningHours`, `checkAccountFreeAt`, `Service`, `Store`, `WriteTx`, `InWriteTx` (`services/scheduling/service.go`), `BookingInput` (`booking.go`), `writeTx.FindRoom`, `CountConfirmed`, `closeRows`, `rollbackOnExit` (`repositories/scheduling`), `bookingRequest`, `toBookingInput`, the RFC 3339 formatter, `authenticated`, `decodeJSON`, `writeJSON`, `allowedMethods`, `toAppError` (`server/rest`).

### Function plan

```go
// services/scheduling/waitlist.go
type WaitlistEntryID int64
type WaitlistStatus string
const (
	WaitlistWaiting  WaitlistStatus = "waiting"
	WaitlistPromoted WaitlistStatus = "promoted"
	WaitlistSkipped  WaitlistStatus = "skipped"
	WaitlistExpired  WaitlistStatus = "expired"
)
type WaitlistEntry struct {
	ID        WaitlistEntryID
	RoomID    RoomID
	RoomName  RoomName
	AccountID accounts.AccountID
	Slot      SlotStart
	Status    WaitlistStatus
	CreatedAt time.Time
}
type NewWaitlistEntry struct{ RoomID RoomID; AccountID accounts.AccountID; Slot SlotStart; CreatedAt time.Time }

func (s *Service) JoinWaitlist(ctx context.Context, caller accounts.Caller, input BookingInput) (WaitlistEntry, error)
//   now := s.now(); slot := parseSlotStart; checkSlotTiming(slot, now, s.location)
//   s.store.InWriteTx(ctx, func(tx WriteTx) error { entry, err = s.joinInTx(ctx, tx, caller.AccountID, input.RoomID, slot, now); return err })
func (s *Service) joinInTx(ctx context.Context, tx WriteTx, account accounts.AccountID, roomID RoomID, slot SlotStart, now time.Time) (WaitlistEntry, error)
//   room := tx.FindRoom                                  -> ErrRoomNotFound
//   checkOpeningHours(room, slot, s.location)            -> ErrOutsideOpeningHours
//   s.checkAccountFreeAt(ctx, tx, account, slot)         -> ErrAlreadyBookedThatHour
//   tx.IsWaiting(account, room.ID, slot)                 -> ErrAlreadyWaiting
//   checkSlotIsFull(ctx, tx, room, slot)                 -> ErrSeatsAvailable
//   entry := tx.InsertWaitlistEntry(NewWaitlistEntry{room.ID, account, slot, now}); entry.RoomName = room.Name
func checkSlotIsFull(ctx context.Context, tx WriteTx, room Room, slot SlotStart) error   // tx.CountConfirmed + hasFreeSeat
func (s *Service) MyWaitlist(ctx context.Context, caller accounts.Caller) ([]WaitlistEntry, error)
//   s.store.WaitingEntriesOfAccountStartingAfter(ctx, caller.AccountID, s.now())

// errors.go: ErrSeatsAvailable, ErrAlreadyWaiting
// WriteTx gains:
//   IsWaiting(ctx, account accounts.AccountID, room RoomID, slot SlotStart) (bool, error)
//   InsertWaitlistEntry(ctx, entry NewWaitlistEntry) (WaitlistEntry, error)   // ON CONFLICT DO NOTHING; no row is ErrAlreadyWaiting
// Store gains:
//   WaitingEntriesOfAccountStartingAfter(ctx, account accounts.AccountID, startsAfter time.Time) ([]WaitlistEntry, error)
//   status waiting, slot_start > startsAfter, joined to rooms for the name, one query
```

`server/rest/waitlist.go`: `waitlistEntryResponse`, `myWaitlistResponse` (json `entries`, never null), `toWaitlistEntryResponse(entry, location)`, `handleJoinWaitlist(service, location) callerHandler`, `handleMyWaitlist(service, location) callerHandler`. `problems.go`: `SeatsAvailable` 409, `AlreadyWaiting` 409, mapped in `toAppError`. `routes.go`: both routes and their `Allow` entries.

A planned function that cannot work as written comes back to the lead unchanged, with the reason.

## Report

Each Must by number with the request and what came back: the migration read back from the database schema, the 201 body, the 400s, one request per refusal with its code, two rooms in one hour, both accounts' `/me/waitlist` bodies and an empty one, the 401s and 405 headers, the `POST /bookings` check. The commit hash.
