# Export

The admin downloads bookings as CSV for a date range, optionally one room.

Rests on: `scheduling` yields export rows; `server/rest` encodes them with `encoding/csv` and guards every cell against formula injection.
