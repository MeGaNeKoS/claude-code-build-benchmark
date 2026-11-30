# Brief: E04/S02/T02 Reschedule

Read `ARCHITECTURE.md` first (its Bookings default). Load the `coding-practices` skill and work from its coder card. This brief is the change map and the function plan: build it as given, and send back to the lead any planned function that cannot work as written. Write each test first and see it fail before its code; report that per Must.

## Must

1. `POST /v1/bookings/{bookingID}/reschedule` with `{"room_id", "start"}` by the owner answers 200 with the booking: same `id` and `created_at`, the new `room_id`, `start`, and `end`, status `confirmed`. Afterwards the old slot's seat is free and the new slot's is taken in the day view, and `GET /v1/me/bookings` shows the new slot.
   Test: `tests/bookings/reschedule_positive_test.go`. Missing: 404.
2. Moving to another room in the same hour is accepted (the booking being moved does not count as "already booked this hour").
   Test: positive file. Missing: 409 `already_booked_this_hour`.
3. Refused, checked in this order, and after each the booking reads back unchanged (room, slot, status, `created_at`): a body failing the T01 Book a seat field rules, 422 `validation_failed`; a start not on the hour, 422 `start_not_on_the_hour`; another person's or a missing booking, 404 `booking_not_found`; a cancelled booking, 409 `booking_cancelled`; a booking whose current slot has started, 409 `slot_started`; the room and slot it already holds, 422 `same_slot`; then every target refusal of T01 Book a seat with its code (`room_not_found`, `slot_started` for the target, `beyond_booking_window`, `outside_opening_hours`, `already_booked_this_hour` for a second booking the person holds in the target hour, `slot_full`). Without a token, 401.
   Test: `tests/bookings/reschedule_negative_test.go`, one table, a row per case, each reading the booking back. Missing: rows answer 200.
4. Two people rescheduling into the last free seat of a slot at once give one 200 and one 409 `slot_full`, and the slot holds capacity bookings.
   Test: positive file, `TestConcurrentReschedulesTakeTheLastSeatOnce`, behind a barrier, run with `-count=20`. Missing: without the transaction, both succeed in some runs.
5. `Book` and `Reschedule` share one function for the target checks (bookable, held this hour, capacity), so no rule is written twice.
   Test: covered by Musts 2 and 3; report the function.
6. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...`, and `go test -race ./...` pass.

## Context

You are `repo-implementer`, the only specialist; you own the whole repository and its git index. Do not edit `backlog/` or `ARCHITECTURE.md`. Do not commit until the lead accepts the task.

### Change map

Responsibility: `services/booking/reschedule.go`: `Reschedule`. `services/booking/book.go`: the shared target check extracted from `Book`. `repositories/booking/bookings.go`: moving a booking. `server/rest/bookings.go`: the route.

Dependency, Boundary: none new.

Seam: the route through `testapp.New`.

Reuse: `Book`, `NewSlot`, `checkBookable`, `FindLiveRoom`, `HoldsConfirmedAt`, `CountConfirmed`, `FindBooking`, `nextBookingStatus` with `eventReschedule`, `ErrBookingNotFound`, `ErrBookingCancelled`, `ErrSlotStarted`, `bookingRequest` and its field checks, `toBookingResponse`, `parseBookingID`, the harness.

### Function plan

Top, `Service.Reschedule(ctx, caller, id, roomID, start)`: `NewSlot`; `Atomically(func(tx) { b := tx.FindBooking` (owner check as Cancel); `nextBookingStatus(b.Status, eventReschedule)`; current slot started: `ErrSlotStarted`; same room and slot: `ErrSameSlot`; `room := tx.FindLiveRoom(roomID)`; `checkSeatFor(tx, caller.ID, room, slot, b.ID, now)`; `tx.MoveBooking(b.ID, room.ID, slot)` `})`.

- `func (s *Service) checkSeatFor(ctx context.Context, tx Tx, person accounts.UserID, room Room, slot Slot, moving BookingID) error`: `checkBookable`; `tx.HoldsConfirmedAtExcept(person, slot, moving)` true is `ErrAlreadyBookedThisHour`; `tx.CountConfirmed(room.ID, slot)` at capacity is `ErrSlotFull`. `Book` calls it with `moving` set to a named zero value `noBooking`.
- `var ErrSameSlot`.
- `Tx`: `HoldsConfirmedAt` becomes `HoldsConfirmedAtExcept(ctx, accounts.UserID, Slot, BookingID) (bool, error)`; gains `MoveBooking(ctx, BookingID, RoomID, Slot) (Booking, error)`, mapping the partial unique index violation to `ErrAlreadyBookedThisHour`.
- rest: `sameSlot` 422 in `toProblem`.

Quoted from the user: "Reschedule is atomic: the old booking stays if the new slot is refused. Into a full slot it's refused; they can join that waitlist themselves. It may move to another room."

Quoted from the user's global instructions (`~/.claude-kokage/CLAUDE.md`): "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

## Report

Answer each Must by number: the test name, its result, and the failing run before its code; the `-count=20` result for Must 4; the shared function for Must 5. List the files created or changed. Give the final output of the commands in Must 6.
