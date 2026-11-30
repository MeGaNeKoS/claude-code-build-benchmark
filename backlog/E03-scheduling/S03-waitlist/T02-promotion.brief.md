# Brief: E03/S03/T02 Promotion when a seat frees

## Must

1. When a cancel frees a seat in a slot with waiting entries, the earliest joined waiting entry for that room and slot (by `created_at`, then id) gets a confirmed booking in that room and slot, created at now; its entry becomes `promoted` with `ended_at` set. The booking appears in the waiter's `GET /me/bookings`, the entry leaves their `GET /me/waitlist`, and the row reads back `promoted`.
2. A reschedule that moves a booking out of a slot promotes into the old room and slot the same way. A reschedule to the same room at another hour promotes into the hour it left.
3. A waiter who holds a confirmed booking at that slot start, in any room, when the seat frees is skipped: the entry becomes `skipped` with `ended_at` set, and the next in line is considered. Promotion repeats while the slot has a free seat and a waiting entry remains, so with every waiter skipped the seat stays free and all their entries read `skipped`.
4. The cancel or reschedule and its promotion run in the same write transaction: if any step fails, nothing of the cancel, move or promotion is written. The `POST /bookings/{id}/cancel` and `/reschedule` responses are unchanged in shape and describe the caller's booking.
5. With capacity 3, three confirmed bookings and at least four waiters, three concurrent cancels give the three seats to the three earliest qualifying waiters, one booking each, and the slot never holds more than 3 confirmed bookings (count read back after the run).
6. The waitlist entry's move from `waiting` to `promoted`, `skipped` or `expired` is owned by one function in `services/scheduling` that refuses every other transition; no other code sets an entry's status or `ended_at`.
7. The promotion is one function that takes a room and a slot, so the room edit task (E03/S04/T01) can call it for each future slot after a capacity increase.
8. One signed commit on `main` following the `meganeko-ai-workflows:git-command` skill, with no Co-Authored-By line. Do not push.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. Read `ARCHITECTURE.md` (Defaults: Waitlist, Concurrency, Rooms). No tests: the user asked for none. Expiry by housekeeping is T03.

Quoted from the user: "Automatic promotion: when a seat frees, the first in line gets the booking. A waiter who already holds a booking for that hour is skipped, their entry dropped, and the next in line promoted." "No notifications. They see it in their bookings." "The seat it frees promotes the waitlist, the same as a cancel." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

### Change map

- **Responsibility.** `services/scheduling/waitlist.go`: the entry transition and the promotion. `services/scheduling/service.go`: cancel and reschedule call the promotion. `repositories/scheduling/waitlist.go`: reading the first waiting entry and writing its end.
- **Dependency.** No new edge.
- **Boundary.** Rows to `WaitlistEntry` in the store.
- **Seam.** `POST /bookings/{id}/cancel` and `POST /bookings/{id}/reschedule` on the running binary.
- **Reuse.** `WaitlistEntry`, `WaitlistStatus` (`services/scheduling/waitlist.go`), `cancelInTx`, `rescheduleInTx`, `ownedConfirmedBooking` (`service.go`), `hasFreeSeat` (`slot.go`), `WriteTx.FindRoom`, `HoldsBookingAt`, `CountConfirmed`, `InsertBooking` (`repositories/scheduling/bookings.go`), `NewBooking` (`booking.go`).

### Function plan

```go
// services/scheduling/waitlist.go
// WaitlistEntry gains EndedAt time.Time (meaningful only when Status is not WaitlistWaiting)
func (e WaitlistEntry) ended(status WaitlistStatus, at time.Time) (WaitlistEntry, error)
//   only from WaitlistWaiting, only to promoted, skipped or expired; any other is an error (a named error in errors.go)
func (s *Service) promoteWaiters(ctx context.Context, tx WriteTx, room Room, slot SlotStart, now time.Time) error
//   loop:
//     confirmed := tx.CountConfirmed(room.ID, slot); !hasFreeSeat(confirmed, room.Capacity) -> return nil
//     entry, found := tx.FirstWaitingEntry(room.ID, slot); !found -> return nil
//     holds := tx.HoldsBookingAt(entry.AccountID, slot)
//     holds: tx.SaveWaitlistEnd(entry.ended(WaitlistSkipped, now)); continue
//     tx.InsertBooking(NewBooking{room.ID, entry.AccountID, slot, now}); tx.SaveWaitlistEnd(entry.ended(WaitlistPromoted, now))

// WriteTx gains:
//   FirstWaitingEntry(ctx, room RoomID, slot SlotStart) (WaitlistEntry, bool, error)   // status waiting, ordered created_at, id
//   SaveWaitlistEnd(ctx, entry WaitlistEntry) error                                      // writes status and ended_at where status is waiting

// services/scheduling/service.go
// cancelInTx: after SaveCancellation, room := tx.FindRoom(booking.RoomID); s.promoteWaiters(ctx, tx, room, booking.Slot, now)
// rescheduleInTx: after SaveMove, oldRoom := tx.FindRoom(booking.RoomID) (the room it left, which may be the same room); s.promoteWaiters(ctx, tx, oldRoom, booking.Slot, now)
```

The loop ends because each pass either returns or ends one waiting entry. Use the `now` each caller already holds.

A planned function that cannot work as written comes back to the lead unchanged, with the reason.

## Report

Each Must by number with the request and what came back: a cancel with waiters, then the waiter's `/me/bookings` and `/me/waitlist` and the entry row; a cross room and a same room reschedule each promoting; a skip followed by a promotion, and an all skipped case with the seat left free; how you showed Must 4 (for example a failure injected in a scratch build, deleted afterwards); the concurrency run with the confirmed count and which waiters got seats. The commit hash.
