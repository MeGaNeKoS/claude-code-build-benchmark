# E06 Export

The admin downloads the bookings of a date range, optionally for one room, as a CSV that is safe to open in a spreadsheet.

Decision: the export is streamed from the booking store and encoded with `encoding/csv` at the HTTP boundary, where formula neutralization also happens.
