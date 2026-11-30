# E04 Booking export

The admin downloads bookings as CSV for a date range and optionally one room, cancelled bookings included, safe to open in a spreadsheet.

Architecture decision: the scheduling context gives export rows; the REST layer encodes them with `encoding/csv` and owns the formula injection guard.
