# Brief: E05/S01/T01 Join and see the waitlist

Read `ARCHITECTURE.md` first (its Waitlist default). Load the `coding-practices` skill and work from its coder card. This brief is the change map and the function plan: build it as given, and send back to the lead any planned function that cannot work as written. Write each test first and see it fail before its code; report that per Must.

## Must

1. `POST /v1/waitlist` with `{"room_id", "start"}` for a full slot answers 201 with `{"room_id", "start", "end", "joined_at"}` (no position, no id), instants through `formatInstant`.
   Test: `tests/waitlist/join_positive_test.go`, a capacity 1 slot booked by A, B joins. Missing: 404.
2. Refused, checked in this order: the T01 Book a seat field rules, 422 `validation_failed`; a start not on the hour, 422 `start_not_on_the_hour`; a missing or deleted room, 404 `room_not_found`; a started slot, 422 `slot_started`; beyond the window, 422 `beyond_booking_window`; outside opening hours, 422 `outside_opening_hours`; a person holding a confirmed booking for that slot start in any room, 409 `already_booked_this_hour`; a slot with a free seat, 409 `slot_has_free_seats`; a person already waiting for that room and slot, 409 `already_waitlisted`. Without a token, 401.
   Test: `tests/waitlist/join_negative_test.go`, one table, a row per case. Missing: rows answer 201.
3. `GET /v1/me/waitlist` answers 200 `{"entries": [...]}` with the caller's entries for slots that have not started, ordered by start then room id, each `{"room_id", "room_name", "start", "end", "joined_at"}` and no position; another person's entries never appear; an entry whose slot has started on the test clock no longer appears; no entries gives `[]`. Without a token, 401.
   Test: `tests/waitlist/my_waitlist_positive_test.go` and `tests/waitlist/my_waitlist_negative_test.go`. Missing: 404.
4. The order the waitlist keeps is the order people joined, ties broken by entry id, so promotion in the next task has a defined order; one entry per person, room, and slot is a unique index.
   Test: covered by Must 2's `already_waitlisted` row (the index) and by the next task's promotion order tests; report the index.
5. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...`, and `go test -race ./...` pass.

## Context

You are `repo-implementer`, the only specialist; you own the whole repository and its git index. Do not edit `backlog/` or `ARCHITECTURE.md`. Do not commit until the lead accepts the task.

### Change map

Responsibility: `services/booking/waitlist.go`: `WaitlistEntry`, `JoinWaitlist`, `OwnWaitlist`, the new errors. `repositories/booking/waitlist.go`: the waitlist queries. `migrations/000NN_waitlist.sql` (next number), with a down step. `server/rest/waitlist.go`: the two routes and shapes. `server/rest/problems.go`: `slotHasFreeSeats` 409, `alreadyWaitlisted` 409.

Dependency, Boundary: none new.

Seam: the two routes through `testapp.New`.

Reuse: `NewSlot`, `checkBookable`, `Atomically`, `FindLiveRoom`, `HoldsConfirmedAtExcept` with `noBooking`, `CountConfirmed`, `bookingRequest` and its field checks, `formatInstant`, `signedIn`, `writeJSON`, `sqlite.IsUniqueViolation`, the harness.

### Schema

`waitlist_entries`: `id INTEGER PRIMARY KEY`, `room_id INTEGER NOT NULL REFERENCES rooms(id)`, `user_id INTEGER NOT NULL REFERENCES users(id)`, `slot_start INTEGER NOT NULL`, `joined_at INTEGER NOT NULL`. Unique index on `(user_id, room_id, slot_start)`. Index on `(room_id, slot_start, joined_at, id)`. A few entries per full slot.

### Function plan

Top, `Service.JoinWaitlist(ctx, caller, roomID, start)`: `NewSlot`; `Atomically(func(tx) { room := tx.FindLiveRoom; checkBookable; tx.HoldsConfirmedAtExcept(caller.ID, slot, noBooking)` true: `ErrAlreadyBookedThisHour`; `tx.CountConfirmed` below capacity: `ErrSlotHasFreeSeats`; `tx.InsertWaitlistEntry` (unique violation: `ErrAlreadyWaitlisted`) `})`.

- `type WaitlistEntry struct { RoomID RoomID; UserID accounts.UserID; Slot Slot; JoinedAt time.Time }`; `type OwnWaitlistEntry struct { Entry WaitlistEntry; RoomName string }`.
- `var ErrSlotHasFreeSeats`, `var ErrAlreadyWaitlisted`.
- `Tx` gains `InsertWaitlistEntry(ctx, WaitlistEntry) error`. `Store` gains `ListOwnWaitlistStartingAfter(ctx, accounts.UserID, after time.Time) ([]OwnWaitlistEntry, error)`.
- `func (s *Service) OwnWaitlist(ctx context.Context, caller accounts.Caller) ([]OwnWaitlistEntry, error)`.

Quoted from the user: "Joining a waitlist is refused for a slot with free seats, and for an hour where they already hold a booking. A waitlist entry ends when the slot starts. People see their own entries, without a position."

Quoted from the user's global instructions (`~/.claude-kokage/CLAUDE.md`): "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

## Report

Answer each Must by number: the test name, its result, and the failing run before its code; the index for Must 4. List the files created or changed. Give the final output of the commands in Must 5.
