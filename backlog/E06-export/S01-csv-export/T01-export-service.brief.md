# Brief: E06/S01/T01 Export service

## Must

1. `exportRange(from, to *LocalDate) (LocalDate, LocalDate, error)` requires both dates and then applies the existing range rule (`checkRange`): a missing `from` is a field problem `from`/`required`, a missing `to` is `to`/`required` (both listed when both are missing), `to` before `from` is `to`/`before_from`, more than 366 days apart is `to`/`range_too_long`. Each refusal is a `*ValidationError`.
   Test: table rows: 2026-01-01 to 2026-01-01 accepted; 2026-01-01 to 2027-01-02 (366 days) accepted; 2026-01-01 to 2027-01-03 refused `range_too_long`; to 2025-12-31 refused `before_from`; `from` nil; `to` nil; both nil.
   Missing: the placeholder accepts every row.
2. `Service.ExportBookings(ctx, query ExportQuery) (iter.Seq2[ExportRow, error], error)` returns the range refusal, or `ErrRoomNotFound` for a `Room` that never existed, before any page is read. A deleted room is accepted.
   Test (fake store): each Must 1 refusal through `ExportBookings` returns the error and no page read; an unknown room gives `ErrRoomNotFound` with no page read; a deleted room returns a sequence.
3. The pages it reads cover the local date range in the system zone: `From` is the start of `from`'s local day, `To` the start of the day after `to`, the room filter is passed as given, and `Limit` is `exportPageSize` (500).
   Test: in `Europe/Berlin`, 2026-03-29 to 2026-03-29 reads `From` 2026-03-28T23:00:00Z and `To` 2026-03-29T22:00:00Z; a query with a room passes that room ID.
4. The sequence yields every booking the store returns, in the store's order, page after page: each next page is read with `After` set to the cursor of the previous page's last row, and reading stops after a page shorter than `Limit`. Each row carries the booking, its room name, and its person's email.
   Test: a fake store holding 1001 listings: the consumer receives all 1001 in order; the store was read three times, the second time after row 500 and the third after row 1000.
   Missing: only the first page arrives.
5. Emails come from `EmailDirectory.EmailsByID` once per page, with the distinct accounts of that page.
   Test: in the Must 4 run, three lookups, each with that page's distinct accounts; a page of 500 bookings by 2 people asks for 2 IDs.
6. A consumer that stops early stops the reading: no page after the one holding the last row it took is read.
   Test: break after the first row; the store was read once.
7. A failure while streaming is yielded once as the sequence's error, after the rows already yielded, and nothing follows it: a page read error, an email lookup error, or a booking whose account has no email.
   Test: rows for each: the store fails on the second read (500 rows, then the error); the lookup fails on the first page (the error first); an account missing from the lookup's answer (an error naming the booking).
8. `LocalDate` gains an exported `String() string` giving `YYYY-MM-DD`.
   Test: 2026-03-29 gives `2026-03-29`.
9. The `Store` interface gains `RoomInHistory(ctx, id RoomID) (Room, error)` (deleted rooms included, `ErrRoomNotFound` when none) and `ExportPage(ctx, page ExportPage) ([]BookingListing, error)`. The sqlite store gets typed placeholders for both returning an exported `ErrExportNotBuilt`; the store task builds them.
10. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Export) holds the rules: "`from` and `to` are required local dates, inclusive, at most 366 days apart; `room_id` is optional and may name a deleted room." "It streams every booking whose slot starts in the range, cancelled ones included, waiting entries not, ordered by slot start, then room name, then creation." The ticket: "emails fetched from accounts per page, not per row." The order itself is the store's (next task); this task passes the store's order through.

Change map:
- Responsibility: `services/booking/` gains a new `export.go` (`ExportQuery`, `ExportRow`, `ExportPage`, `ExportCursor`, `exportPageSize`, `exportRange`, `ExportBookings`, the page iteration and the per page email join); `errors.go` gains `fieldFrom` and `codeRequired`; `grid.go` gains `LocalDate.String`; `store.go` gains the two methods. `repositories/booking/` gains the two placeholders and `ErrExportNotBuilt` (a new `export.go` there).
- Dependency: none new.
- Seam: `booking.Service` with the fake store and fake email directory; `exportRange` by table test.
- Reuse: `checkRange`, `rangeProblem`'s shape, `LocalDate.startIn`, `addDays`, `localDateLayout`, `distinctAccounts`, the email check of `slotBookings` (`services/booking/day_view.go`) for the missing email error, the fake store and `fake_emails_test.go`.

Types:

```go
type ExportQuery struct {
	From, To *LocalDate
	Room     *RoomID
}

type ExportRow struct {
	Booking  Booking
	RoomName string
	Email    accounts.Email
}

type ExportCursor struct {
	Start     time.Time
	RoomName  string
	CreatedAt time.Time
	ID        BookingID
}

type ExportPage struct {
	From, To time.Time
	Room     *RoomID
	After    *ExportCursor
	Limit    int
}
```

Function plan, in fill order:

```go
func (s *Service) ExportBookings(ctx context.Context, query ExportQuery) (iter.Seq2[ExportRow, error], error) {
	first, last, err := exportRange(query.From, query.To)
	if err != nil {
		return nil, err
	}
	if err := s.checkExportRoom(ctx, query.Room); err != nil {
		return nil, err
	}
	page := ExportPage{From: first.startIn(s.location), To: last.addDays(1).startIn(s.location), Room: query.Room, Limit: exportPageSize}
	return s.exportRows(ctx, page), nil
}
```

- `exportRange(from, to *LocalDate) (LocalDate, LocalDate, error)`: Must 1.
- `(s *Service) checkExportRoom(ctx context.Context, room *RoomID) error`: nil room passes; otherwise `RoomInHistory`'s error.
- `(s *Service) exportRows(ctx context.Context, page ExportPage) iter.Seq2[ExportRow, error]`: reads a page, joins its emails, yields its rows, moves the cursor, stops on a short page, an error, or a consumer stop.
- `(s *Service) withExportEmails(ctx context.Context, listings []BookingListing) ([]ExportRow, error)`: one lookup, then each listing's email or the missing email error.
- `cursorAfter(listing BookingListing) ExportCursor`.

Tests: `services/booking/export_positive_test.go` and `export_negative_test.go`; extend the fake store with the two methods and a record of the pages it was asked for.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
