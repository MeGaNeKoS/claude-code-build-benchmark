# Brief: E03/S02/T05 Reschedule a booking

## Must

1. `POST /bookings/{id}/reschedule` with `{"room_id": n, "slot_start": "<RFC 3339>"}` by the owner answers 200 with the booking in the `POST /bookings` shape: the same `id` and `created_at`, the new `room_id`, `room_name`, `slot_start`, `slot_end`, status `confirmed`.
2. After a move the old slot's `seats_taken` drops by one and the new slot's rises by one, shown in both day views; with capacity 1, another account can then book the old slot.
3. Body errors are those of `POST /bookings`: a `slot_start` not RFC 3339 is 400 `invalid_field` with field `slot_start`; a missing field, a non integer `room_id`, or an unknown field is 400 `invalid_request`.
4. Then, in this order, in one write transaction: unknown booking, non positive or non integer id, or not the owner (the admin included) 404 `booking_not_found`; already cancelled 409 `booking_cancelled`; the booking's current slot start at or before now 422 `slot_started`; the new start off the local hour grid 422 `slot_not_on_grid`; new start at or before now 422 `slot_started`; beyond the 30 day horizon 422 `slot_beyond_horizon`; room unknown, deleted, or non positive 404 `room_not_found`; same room and same slot start as now 422 `same_slot`; outside that weekday's opening hours 422 `outside_opening_hours`; the owner holds another confirmed booking at the new start 409 `already_booked_that_hour`; the new slot holds capacity confirmed bookings 409 `slot_full`.
5. On every refusal the booking is unchanged: the same room, slot and status in `GET /me/bookings` afterwards, shown after at least the `slot_full` and `already_booked_that_hour` refusals.
6. Moving to another room at the same hour is allowed (the owner's own booking at that hour is the one being moved, so it does not count as another booking); moving to the same room at another hour is allowed.
7. The current slot started refusal is shown with a stand in clock in a scratch entry in the ignored `bin/scratch` folder, deleted afterwards.
8. No token is 401. `/bookings/{id}/reschedule` answers 405 with `Allow: POST` for other methods.
9. The opening hours, own hour, and seat checks are written once and shared by booking and rescheduling; `POST /bookings` answers exactly as before (one booking and one `slot_full` shown after the change).
10. One signed commit on `main` following the `meganeko-ai-workflows:git-command` skill, with no Co-Authored-By line. Do not push.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. Read `ARCHITECTURE.md` (Defaults: Bookings, Errors). No tests: the user asked for none. Waitlist promotion on the freed seat is a later task (E03/S03/T02).

Quoted from the user: "Only the owner cancels or reschedules, until the slot starts." "Reschedule is atomic: the old booking stays if the new slot is refused. Into a full slot it's refused; they can join that waitlist themselves. It may move to another room." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

### Change map

- **Responsibility.** `services/scheduling`: the reschedule rules and the move of a booking. `repositories/scheduling`: writing the moved room and slot. `server/rest`: the route, one problem code.
- **Dependency.** No new edge.
- **Boundary.** As for `POST /bookings`: JSON to `BookingInput` and path text to `BookingID` in rest.
- **Seam.** `POST /bookings/{id}/reschedule` on the running binary.
- **Reuse.** `parseSlotStart`, `checkSlotTiming`, `isSlotStarted`, `isWithinOpeningHours`, `hasFreeSeat` (`services/scheduling/slot.go`), `Booking`, `BookingInput` (`booking.go`), `cancelInTx`'s find and owner and cancelled steps, `bookInTx` (`service.go`), `WriteTx.FindBooking`, `FindRoom`, `HoldsBookingAt`, `CountConfirmed` (`repositories/scheduling/bookings.go`), `bookingRequest`, `toBookingInput`, `parseBookingID`, `toBookingResponse`, `authenticated`, `decodeJSON`, `writeJSON`, `allowedMethods`, `toAppError` (`server/rest`).

### Function plan

```go
// services/scheduling/booking.go
func (b Booking) requireConfirmed() error                     // ErrBookingCancelled unless confirmed; cancelled() calls it too
func (b Booking) movedTo(room Room, slot SlotStart) (Booking, error)
//   ErrSameSlot when room.ID and slot equal the current ones; else a copy with RoomID, RoomName, Slot replaced

// services/scheduling/errors.go: ErrSameSlot

// services/scheduling/service.go
// WriteTx gains SaveMove(ctx, booking Booking) error
//   writes room_id and slot_start of a confirmed booking; a unique index conflict is ErrAlreadyBookedThatHour
func (s *Service) Reschedule(ctx context.Context, caller accounts.Caller, id BookingID, input BookingInput) (Booking, error)
//   s.store.InWriteTx(ctx, func(tx WriteTx) error { moved, err = s.rescheduleInTx(ctx, tx, caller.AccountID, id, input); return err })
func (s *Service) rescheduleInTx(ctx context.Context, tx WriteTx, account accounts.AccountID, id BookingID, input BookingInput) (Booking, error)
//   now := s.now()
//   booking := s.ownedConfirmedBooking(ctx, tx, account, id)   -> ErrBookingNotFound, ErrBookingCancelled
//   isSlotStarted(booking.Slot, now)                          -> ErrSlotStarted
//   slot := parseSlotStart(input.SlotStart, s.location)        -> ErrSlotNotOnGrid
//   checkSlotTiming(slot, now, s.location)                     -> ErrSlotStarted, ErrSlotBeyondHorizon
//   room := tx.FindRoom(input.RoomID)                          -> ErrRoomNotFound
//   moved := booking.movedTo(room, slot)                       -> ErrSameSlot
//   checkOpeningHours(room, slot, s.location)                  -> ErrOutsideOpeningHours
//   if slot differs from booking.Slot: s.checkAccountFreeAt(ctx, tx, account, slot) -> ErrAlreadyBookedThatHour
//   s.checkSeatFree(ctx, tx, room, slot)                       -> ErrSlotFull
//   tx.SaveMove(moved); return moved
func (s *Service) ownedConfirmedBooking(ctx context.Context, tx WriteTx, account accounts.AccountID, id BookingID) (Booking, error)
//   tx.FindBooking, the owner check, booking.requireConfirmed(); cancelInTx uses it too, keeping its result order
func checkOpeningHours(room Room, slot SlotStart, location *time.Location) error
func (s *Service) checkAccountFreeAt(ctx context.Context, tx WriteTx, account accounts.AccountID, slot SlotStart) error
func (s *Service) checkSeatFree(ctx context.Context, tx WriteTx, room Room, slot SlotStart) error
// bookInTx calls checkOpeningHours, checkAccountFreeAt, checkSeatFree in its existing order.
```

`server/rest/bookings.go`: `handleReschedule(service, location) callerHandler`: decode the body with `toBookingInput` first (400s), then parse the id, then call the service. `problems.go`: `SameSlot` 422, mapped in `toAppError`. `routes.go`: the route and its `Allow` entry.

A planned function that cannot work as written comes back to the lead unchanged, with the reason.

## Report

Each Must by number with the request and what came back: the 200 body, the four day view counts, one request per refusal with its code, `/me/bookings` after the two named refusals, the cross room and same room moves, the scratch clock output, the 401 and 405 header, the `POST /bookings` check. The commit hash.
