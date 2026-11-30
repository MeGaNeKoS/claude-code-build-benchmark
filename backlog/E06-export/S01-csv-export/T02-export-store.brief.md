# Brief: E06/S01/T02 Export store

## Must

1. `Store.ExportPage(ctx, page booking.ExportPage) ([]booking.BookingListing, error)` returns at most `page.Limit` bookings whose start is at or after `page.From` and before `page.To`, confirmed and cancelled, each with the name of its room from the rooms table (deleted rooms included), ordered by start, then room name as stored (SQLite's default byte order), then creation, then booking ID. With `page.After` set, it returns only the bookings that come after that cursor in this order. With `page.Room` set, only that room's. Waiting entries never appear.
   Test (real SQLite): bookings across two rooms and one deleted room, with ties on start, on start and room name (a live and a deleted room sharing a name), and on start, room name, and creation; read with `Limit` 2 page after page, each next page after the cursor of the previous last row, they join into the same list as one read with `Limit` 100, and that list is the stated order; a waiting entry in range is absent.
   Missing: the placeholder returns `ErrExportNotBuilt`.
2. The range is half open: a booking starting exactly at `From` is in, one starting exactly at `To` is out.
   Test: rows at `From`, `To` minus an hour, and `To`.
3. The room filter returns only that room's bookings, for a deleted room too.
   Test: filter on the deleted room returns its bookings only; filter on a live room returns its bookings only.
4. Both states come back with their stored fields: a cancelled booking with its `CancelledAt`, a confirmed one with a zero `CancelledAt`.
   Test: one of each, compared whole.
5. `Store.RoomInHistory(ctx, id)` returns the room whether deleted or not, and `booking.ErrRoomNotFound` for an ID never stored.
   Test: a live room, a deleted room, an unknown ID.
6. The placeholders and `ErrExportNotBuilt` are gone.
   Test: `rg -n ErrExportNotBuilt` finds nothing.
7. Through `booking.Service` on the real store, `ExportBookings` over 1001 bookings yields all 1001 in the store's order.
   Test: seed by direct inserts, consume the sequence, compare IDs with one `ExportPage` read of `Limit` 2000.
8. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Export): "It streams every booking whose slot starts in the range, cancelled ones included, waiting entries not, ordered by slot start, then room name, then creation." (Storage): "Instants are stored as Unix seconds in UTC." The service side (`ExportPage`, `ExportCursor`, `ExportBookings`) is built and committed by E06/S01/T01.

Change map:
- Responsibility: `repositories/booking/export.go` (made with T01's placeholders) holds `ExportPage`, `RoomInHistory`, and their queries.
- Dependency: none new.
- Seam: `bookingrepo.New(db)` on a temporary SQLite file; `booking.Service` on it for Must 7.
- Reuse: `scanBookingListing`, `bookingRow`, `collectRows`, `storeError`, `scanRoom`, the room columns of `liveRoomsQuery` (`repositories/booking/bookings.go`, `rooms.go`); test helpers `openTestStore`, `mustCreateRoom`, `mustSoftDeleteRoom`, `mustInsertBooking`, `seedAccounts`, `newBookingService`, and the waitlist helpers for the waiting entry row.

Function plan:

- `(s *Store) ExportPage(ctx context.Context, page booking.ExportPage) ([]booking.BookingListing, error)`: one query, the cursor and the room as bound parameters; with no cursor or no room, a query form that does not restrict on them.
- `(s *Store) RoomInHistory(ctx context.Context, id booking.RoomID) (booking.Room, error)`: like `liveRoomByID` without the `deleted_at` condition.

Tests: `repositories/booking/export_positive_test.go` and `export_negative_test.go`.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
