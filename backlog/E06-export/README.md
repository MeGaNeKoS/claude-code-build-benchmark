# Export

The admin downloads bookings as CSV for a date range, optionally one room, cancelled bookings included, safe to open in a spreadsheet.

Rests on: `booking` supplies the rows and `accounts` the emails; `rest` streams them through `encoding/csv` and guards every cell against formula injection.
