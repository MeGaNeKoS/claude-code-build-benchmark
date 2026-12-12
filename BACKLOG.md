# Room booking backlog

Approval covers [the architecture](ARCHITECTURE.md) and the work below. Work proceeds in order, one item at a time on main. Each item includes its function plan before implementation, a run through the real entry point and a signed local commit. Record the request or command and observed result. Use disposable local data and the actual service. No push.

## Foundation

### 01. Local Go setup

Pin the module to Go 1.26.11 using the installed launcher. Resolve and pin compatible SQLite and Goose releases in the module files. Build a pinned golangci-lint release into ignored `bin/` with the same toolchain. Keep tooling dependencies outside the application module.

**Run** the Go version command in the repository, inspect the local lint binary's build information and invoke that binary by path. Show Go 1.26.11 and ignored output. Leave `~/go/bin` unchanged.

### 02. Settings and SQLite

Build configuration, local directory handling, connection pools and embedded Goose migration startup. Define the settings table and zone guard. Add each remaining schema change with its owning item, including indexes, constraints and a reverse migration or an explicit reason it cannot be reversed.

**Run** against a new database and restart with the same file. Show stable schema version, effective connection settings, rejection of bad configuration, an inaccessible path and a changed zone. Run migration reversals on disposable data.

### 03. HTTP process

Wire HTTP, strict request decoding, request IDs, a single Problem Details formatter, structured request logs, timeouts, panic handling, health, readiness and shutdown. Keep readiness dependent on successful initialization as each startup step is added.

**Run** the server and request both probes, an unknown path and a wrong method. Show status, request ID and corresponding log. Show interrupt shutdown and the shared SIGTERM registration. Exercise SIGTERM on a host that delivers it and mark any unavailable signal run explicitly.

## Accounts

### 04. Admin and signup

Add accounts, canonical email validation, password derivation, unique admin enforcement, config bootstrap, rotation and member signup. Activate session revocation with session storage in item 05.

**Run** first startup, repeat startup, changed admin credentials and conflicting admin email. Register accounts with passwords of 11, 12, 128 and 129 characters, including Unicode. Show canonical duplicate, invalid mailbox, attempted role assignment, malformed JSON and oversized body refusals. Inspect only credential metadata in disposable storage.

### 05. Sessions and access

Add hashed token storage, session creation, bearer authentication, role checks, expiry, sign out and admin rotation revocation. Add the rolling failure window, per email serialization and pruning.

**Run** valid and invalid sign ins, concurrent attempts and an unknown account. Show five failures then a blocked correct password, independent access for another email, persistence over restart and release as the oldest failure expires. Exercise the expiry boundary using dated records. Show separate sessions, revocation of one, expired tokens and admin rotation. Confirm logs omit sensitive fields.

## Rooms and time

### 06. Room administration and browsing

Add rooms, weekly periods, creation, listing, detail, edits and soft deletion. Require admin access for writes. Apply the booking and queue protections in items 09 and 11 before release.

**Run** create, read, edit and retire as admin. Show member write refusal, missing authentication, duplicate names, invalid capacities, split opening periods, closed weekdays, overlaps, fractional hours and midnight end. Show retired rooms absent from active reads.

### 07. Slot calendar, day view and availability

Define the shared slot calculation for reads, writes and exports. Add booking storage, confirmed owner uniqueness, day occupancy and available room queries. Restrict booked identities to admins.

**Run** a normal day, a closed day and split hours. With separate databases configured for America/New_York, show 23 starts on 2026-03-08 and 25 on 2026-11-01 for a room open all day. Distinguish both 01:00 offsets. Show a fractional change in Australia/Lord_Howe. Check impossible times, wrong offsets, off grid input, the current hour and local days 30 and 31 through the availability route.

## Reservations

### 08. Reserve and read

Add one seat allocation under an immediate transaction. Enforce capacity and personal conflicts in every room. Add personal list and detail with ownership checks and pagination.

**Run** simultaneous requests for the final seat, and one person racing for two rooms at one hour. Show one winner in each race. Show adjacent hours, repeated reservations, invalid slots, a full room and multiple bookings on distinct days. Compare member and admin schedules, availability and personal reads. Verify another account cannot read a private record.

### 09. Protect room changes

Validate proposed hours, capacity and retirement against all future confirmations inside the same transaction as the edit.

**Run** a reduction to the occupied count and one below it, a closing period with reservations, an unrelated edit and deletion with future bookings. Show the first affected slot and unchanged room on refusal. Show historical bookings survive retirement and a simultaneous room edit and reservation cannot strand a booking.

### 10. Cancel and move

Add owner cancellation, cancellation timestamp, same ID rescheduling and atomic same room or cross room moves. Keep a single seat release operation for both paths.

**Run** an owner move to a different hour and a different room at the same hour. Refuse a full destination, personal conflict, unchanged destination, a started slot and changes by another member or admin. Read the original after refusal. Show cancellation retained, occupancy reduced, repeat cancellation refused and room deletion allowed after the last future confirmation is cancelled.

### 11. Waitlist and promotion

Add durable queue order, join, own list, withdrawal and expiry. Connect promotion to every seat release and capacity increase. Remove invalidated waits on changed hours or retirement. Keep promotion and the triggering write in one transaction.

**Run** with several people waiting. Show refusal for a free slot, duplicate entry, personal conflict and an expired slot. Show no positions or other owners' entries. Withdraw one entry and restart to demonstrate preserved order. Give the first waiter a booking elsewhere, cancel a seat and show that entry removed and the next person confirmed. Repeat with a move, multiple seats added, an exhausted queue and a competing booking request. Show same hour queue refusal while keeping the original reservation. Show expired entries absent, removed slots cleared and no promotion on a failed move.

## Export and delivery

### 12. Admin CSV

Add range and room filtering, consistent snapshot reads, streaming CSV, exact column order, local timestamps and spreadsheet protection.

**Run** member denial, invalid filters, header only results and a populated export. Include cancelled rows, a retired room, repeated local hours with different offsets and dates crossing UTC midnight. Show room filtering, unchanged booking ID after a move, empty cancellation fields on confirmations, escaped commas and quotes, guarded formula prefixes and absence of waiters.

### 13. Local operation and handoff

Write the README with the exact tool versions, local build and lint commands, configuration, startup, migrations, proxy assumptions, admin rotation, endpoint examples, error codes, CSV behavior and shutdown. Document data location, permissions, single process operation and recovery after an interrupted request. Keep production credentials out of the repository.

**Run** the pinned build, repository local lint and the built executable on this machine. Exercise a complete signup, reservation, promotion and export using the API. Restart on the same SQLite file and show retained state. Demonstrate bounded lock failure, disconnect during export and shutdown with a request in flight. Report any unobserved behavior explicitly. Leave a clean main branch with signed commits and no remote push.
