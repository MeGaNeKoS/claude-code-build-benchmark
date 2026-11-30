# Brief: E03/S02/T01 Room change service

## Must

1. `strandedSlots(room Room, future []SlotCount, location *time.Location) []time.Time` returns, in the order given, the start of each slot in `future` whose `Confirmed` exceeds `room.Capacity` or whose start `slotOpen` refuses under `room.Hours`. `SlotCount` is `{Start time.Time; Confirmed int}`.
   Test: table rows, in `Europe/Berlin`: capacity lowered to exactly the booked count (none stranded); one below (that slot); Monday hours narrowed from 8 to 18 to 8 to 12 with a booked Monday 14:00 (that slot); Monday made closed with two booked Monday slots (both); a slot both over capacity and closed listed once.
   Missing: the placeholder returns nil, failing every refusing row.
2. `Service.ReplaceRoom(ctx, id RoomID, input RoomInput) (Room, error)` checks `input` with the create rules first (a `*ValidationError` without calling the store), then, in the store's write transaction, refuses with `*EditStrandsBookingsError` when `strandedSlots` is not empty, else stores and returns the room with the same ID and created at and the new name, capacity, and hours.
   Test: fake store; a room with a confirmed booking tomorrow at 10:00; replace with a new name and capacity 1: the returned and stored room have the new fields, the old ID and created at; an invalid input (capacity 0) gives `*ValidationError` and the fake store records no replace call.
3. `EditStrandsBookingsError` is `{Slots []time.Time; Total int}`: `Slots` holds the first 20 stranded starts (`maxListedStrandedSlots`), `Total` the number of all of them. A refused replace stores nothing.
   Test: 25 future slots booked, capacity cut below them: `len(Slots)` 20, the first 20 starts in order, `Total` 25; the stored room is unchanged.
4. Only slots not yet started count: the store passes in `RoomEditView.FutureSlots` only the confirmed counts of slots starting after the `StartsAfter` instant the service sets to `Deps.Now()`. A booked slot that has started never blocks an edit.
   Test: fake store holding two confirmed bookings in a slot an hour ago and two in a slot starting at now (both started), capacity cut to 1; the replace succeeds, and the fake store records `StartsAfter` equal to the clock.
   Missing: a `StartsAfter` of the zero time makes the fake store return the started slots, and the replace is refused.
5. A missing or deleted room returns `ErrRoomNotFound` from `ReplaceRoom` and `DeleteRoom`. A new name equal ignoring case to another live room returns `ErrRoomNameTaken` (the store's refusal); renaming a room to its own name in another case is accepted.
   Test: fake store rows.
6. `Service.DeleteRoom(ctx, id RoomID) error` refuses with `ErrRoomHasFutureBookings` when any slot not yet started holds a confirmed booking, else marks the room deleted at `Deps.Now()` in the store's write transaction.
   Test: fake store: with a future booking (refused, room still live); with only a past booking (deleted, `RoomByID` then gives `ErrRoomNotFound`).
7. The sqlite store in `repositories/booking` keeps satisfying `Store` with typed placeholders for `ReplaceRoom` and `DeleteRoom`, returning an exported `ErrRoomChangesNotBuilt` (text `bookingrepo: room changes are not built`), each tested to return it without calling `Decide`. The store task replaces them.
8. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./services/booking/... ./repositories/booking/...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Rooms, Storage) holds the rules. Promotion on a capacity raise and dropping waiting entries on delete arrive with the waitlist epic; nothing here prepares for them.

Change map:
- Responsibility: `services/booking/` gains a new `room_change.go` holding `SlotCount`, `RoomEditView`, `RoomReplace`, `RoomDelete`, `EditStrandsBookingsError`, `strandedSlots`, `ReplaceRoom`, `DeleteRoom`. `store.go` gains the two methods; `errors.go` gains `ErrRoomHasFutureBookings`. `repositories/booking/` gains the placeholders in a new `room_changes.go`.
- Dependency: none new.
- Seam: `booking.Service` with the fake store; `strandedSlots` by table tests.
- Reuse: `checkRoom`, `Room`, `RoomID`, `RoomInput`, `slotOpen`, `ErrRoomNotFound`, `ErrRoomNameTaken`, the fake store (`services/booking`).

Function plan, in fill order:

```go
type RoomEditView struct {
	Room        Room
	FutureSlots []SlotCount
}

type RoomReplace struct {
	ID          RoomID
	StartsAfter time.Time
	Decide      func(view RoomEditView) (Room, error)
}

type RoomDelete struct {
	ID          RoomID
	StartsAfter time.Time
	DeletedAt   time.Time
	Decide      func(view RoomEditView) error
}

func (s *Service) ReplaceRoom(ctx context.Context, id RoomID, input RoomInput) (Room, error) {
	checked, err := checkRoom(input)
	if err != nil {
		return Room{}, err
	}
	decide := func(view RoomEditView) (Room, error) {
		return replacedRoom(view, checked, s.location)
	}
	return s.store.ReplaceRoom(ctx, RoomReplace{ID: id, StartsAfter: s.now(), Decide: decide})
}

func (s *Service) DeleteRoom(ctx context.Context, id RoomID) error {
	now := s.now()
	return s.store.DeleteRoom(ctx, RoomDelete{ID: id, StartsAfter: now, DeletedAt: now, Decide: checkRoomDeletable})
}
```

- `Store.ReplaceRoom(ctx context.Context, replace RoomReplace) (Room, error)`: contract for the store task: in one write transaction, load the live room (else `ErrRoomNotFound`) and the confirmed count per start for starts after `StartsAfter`, ordered by start; call `Decide`; on nil error write the returned room's name, name key, capacity, and hours, and return it; a live name key taken by another room is `ErrRoomNameTaken`.
- `Store.DeleteRoom(ctx context.Context, del RoomDelete) error`: the same load; call `Decide`; on nil mark deleted at `DeletedAt`.
- `replacedRoom(view RoomEditView, input RoomInput, location *time.Location) (Room, error)`: the view's room with the input's fields, refused per Must 1 and 3.
- `checkRoomDeletable(view RoomEditView) error`: `ErrRoomHasFutureBookings` when any future slot has a confirmed booking.
- `(e *EditStrandsBookingsError) Error() string`.

Tests: positive and negative files for room changes (service) and for the stranding rule; extend the fake store.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Room edits that would strand existing bookings are refused." "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
