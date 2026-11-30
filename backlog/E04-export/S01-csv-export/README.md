# S01 CSV export

As the admin, I can export bookings as CSV, filtered by date range and room, with cancelled bookings and without waitlist entries.

## Acceptance criteria

- Only the admin can export.
- Columns: booking id, room, slot start, slot end, email, status, created at, cancelled at.
- Cancelled bookings are included; waitlist entries are not.
- A cell that a spreadsheet would read as a formula is neutralized.
