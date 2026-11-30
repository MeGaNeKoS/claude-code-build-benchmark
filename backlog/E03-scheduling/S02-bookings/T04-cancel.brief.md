# Brief: E03/S02/T04 Cancel a booking

## Must

1. `POST /bookings/{id}/cancel` (no body) by the booking's owner before its slot starts answers 200 with the booking in the `POST /bookings` shape, `"status": "cancelled"` and `cancelled_at` set to now in RFC 3339 in the system zone.
2. After a cancel the seat is free: the day view's `seats_taken` for that slot drops by one, and another account can book the slot when it was full. The owner can book that same hour again.
3. The row stays in `bookings` with status `cancelled` and `cancelled_at` set; the booking no longer appears in `GET /me/bookings`.
4. Another account's booking, an unknown id, or a non positive or non integer id answers 404 `booking_not_found`. The admin cancelling someone else's booking gets the same 404.
5. Checks run in this order inside one write transaction: not found or not the owner 404 `booking_not_found`; already cancelled 409 `booking_cancelled`; slot start at or before now 422 `slot_started`. The last is shown with a stand in clock in a scratch entry in the ignored `bin/scratch` folder, deleted afterwards, both at exactly the slot start and after it.
6. No token is 401. `/bookings/{id}/cancel` answers 405 with `Allow: POST` for other methods.
7. The status change confirmed to cancelled is owned by one function in `services/scheduling` that refuses every other transition; no other code sets a booking's status or `cancelled_at`.
8. One signed commit on `main` following the `meganeko-ai-workflows:git-command` skill, with no Co-Authored-By line. Do not push.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. Read `ARCHITECTURE.md` (Defaults: Bookings, Errors). No tests: the user asked for none. Waitlist promotion on a freed seat is a later task (E03/S03/T02); this task only frees the seat.

Quoted from the user: "Only the owner cancels or reschedules, until the slot starts. Cancelled bookings stay as records." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

### Change map

- **Responsibility.** `services/scheduling`: the cancel rules and the status transition. `repositories/scheduling`: reading one booking and writing the cancelled state in the write transaction. `server/rest`: the route, the id parsing, two problem codes.
- **Dependency.** No new edge.
- **Boundary.** Path text to `scheduling.BookingID` in rest; rows to `Booking` in the store.
- **Seam.** `POST /bookings/{id}/cancel` on the running binary.
- **Reuse.** `Booking`, `BookingStatus`, `BookingID` (`services/scheduling/booking.go`), `checkSlotTiming` or the started rule inside it and `ErrSlotStarted` (`services/scheduling/slot.go`, `errors.go`), `InWriteTx`, `writeTx`, `scanAccountBooking` and the booking columns joined to rooms (`repositories/scheduling/bookings.go`), `parseRoomID` as the pattern for the id, `toBookingResponse`, `authenticated`, `writeJSON`, `allowedMethods`, `toAppError` (`server/rest`).

### Function plan

```go
// services/scheduling/booking.go
func (b Booking) cancelled(at time.Time) (Booking, error)   // confirmed -> cancelled with CancelledAt = at; ErrBookingCancelled otherwise
func isSlotStarted(slot SlotStart, now time.Time) bool       // reuse the rule checkSlotTiming uses; one definition only

// services/scheduling/errors.go: ErrBookingNotFound, ErrBookingCancelled

// services/scheduling/service.go
// WriteTx gains:
//   FindBooking(ctx, id BookingID) (Booking, error)                  // ErrBookingNotFound; any status, with room name
//   SaveCancellation(ctx, booking Booking) error                     // writes status and cancelled_at of a booking cancelled() returned
func (s *Service) Cancel(ctx context.Context, caller accounts.Caller, id BookingID) (Booking, error)
//   s.store.InWriteTx(ctx, func(tx WriteTx) error { booking, err = s.cancelInTx(ctx, tx, caller.AccountID, id); return err })
func (s *Service) cancelInTx(ctx context.Context, tx WriteTx, account accounts.AccountID, id BookingID) (Booking, error)
//   booking := tx.FindBooking(id)                       -> ErrBookingNotFound
//   booking.AccountID != account                        -> ErrBookingNotFound
//   cancelled, err := booking.cancelled(s.now())        -> ErrBookingCancelled
//   isSlotStarted(booking.Slot, now)                    -> ErrSlotStarted
//   tx.SaveCancellation(cancelled)
//   return cancelled
```

Use one `now` value per call. The already cancelled check comes before the started check, so `cancelled()` is called before `isSlotStarted` as listed; if that makes the transition function's job unclear, keep the order of the results in Must 5 and report the shape you chose.

`server/rest/bookings.go`: `parseBookingID(raw string) (scheduling.BookingID, error)` (anything not a positive integer is `booking_not_found`), `handleCancel(service, location) callerHandler`. `problems.go`: `BookingNotFound` 404, `BookingCancelled` 409, mapped in `toAppError`. `routes.go`: the route and its `Allow` entry.

A planned function that cannot work as written comes back to the lead unchanged, with the reason.

## Report

Each Must by number with the request and what came back: the 200 body, the day view count before and after, the rebook into a full slot, the row read back, `/me/bookings` after, each refusal body, the scratch clock output at and after slot start, the 401 and 405 header. The commit hash.
